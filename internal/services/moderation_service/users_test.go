package moderation_service

import (
	"context"
	"errors"
	"testing"

	"api-aprop/internal/models/moderation_model"
	"api-aprop/internal/models/report_model"
	"api-aprop/internal/repositories/moderation_repository"
)

const otherAdminID = "9b1deb4d-3b7d-4bad-9bdd-2b0d7b3dcb6d"

type fakeAccounts struct {
	disabled, enabled []string
	err               error
}

func (f *fakeAccounts) DisableUser(ctx context.Context, uid string) error {
	if _, ok := ctx.Deadline(); !ok {
		return errors.New("the call to Firebase must have a timeout")
	}
	f.disabled = append(f.disabled, uid)
	return f.err
}

func (f *fakeAccounts) EnableUser(_ context.Context, uid string) error {
	f.enabled = append(f.enabled, uid)
	return f.err
}

func userTarget(t *testing.T, id, state string, isAdmin bool) moderation_model.UserTarget {
	return moderation_model.UserTarget{ID: uuid(t, id), FirebaseUID: "fb-" + id[:4], AccountState: state, IsAdmin: isAdmin}
}

func TestDeactivateUser(t *testing.T) {
	repo := &fakeRepository{userTarget: userTarget(t, creatorID, moderation_model.AccountActive, false)}
	accounts := &fakeAccounts{}
	svc := NewModerationService(repo, &fakeReports{}).WithAccountDisabler(accounts)
	got, err := svc.DeactivateUser(context.Background(), moderator(t), creatorID, "  insults reiterats ")
	if err != nil {
		t.Fatal(err)
	}
	if repo.deactivated != 1 || repo.gotReason != "insults reiterats" {
		t.Fatalf("deactivated %d times with reason %q", repo.deactivated, repo.gotReason)
	}
	if !got.FirebaseSynced || len(accounts.disabled) != 1 || accounts.disabled[0] != "fb-7c9e" {
		t.Fatalf("firebase synced %v, disabled %v", got.FirebaseSynced, accounts.disabled)
	}
	if got.ReportID != 11 || got.WithdrawnEvents != 2 || got.User.ID != uuid(t, creatorID) {
		t.Fatalf("deactivation = %+v", got)
	}
}

func TestDeactivateUserWithoutFirebase(t *testing.T) {
	// The database change is the source of truth: a Firebase failure is reported, not returned
	for _, svc := range []*ModerationService{
		NewModerationService(&fakeRepository{userTarget: userTarget(t, creatorID, moderation_model.AccountActive, false)}, &fakeReports{}),
		NewModerationService(&fakeRepository{userTarget: userTarget(t, creatorID, moderation_model.AccountActive, false)}, &fakeReports{}).
			WithAccountDisabler(&fakeAccounts{err: errors.New("firebase down")}),
	} {
		got, err := svc.DeactivateUser(context.Background(), moderator(t), creatorID, "spam")
		if err != nil || got.FirebaseSynced {
			t.Fatalf("DeactivateUser = %+v, %v; want success without Firebase sync", got, err)
		}
	}
}

func TestDeactivateUserRules(t *testing.T) {
	cases := []struct {
		name   string
		target moderation_model.UserTarget
		id     string
		reason string
		want   error
	}{
		{"R14 a moderator does not deactivate themselves", userTarget(t, adminID, moderation_model.AccountActive, true), adminID, "x", ErrSelfModeration},
		{"another moderator", userTarget(t, otherAdminID, moderation_model.AccountActive, true), otherAdminID, "x", ErrTargetIsAdmin},
		{"already deactivated", userTarget(t, creatorID, moderation_model.AccountDeactivated, false), creatorID, "x", ErrUserDeactivated},
		{"invalid id", moderation_model.UserTarget{}, "abc", "x", ErrInvalidUserID},
		{"without reason", userTarget(t, creatorID, moderation_model.AccountActive, false), creatorID, "  ", ErrInvalidReason},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo := &fakeRepository{userTarget: c.target}
			accounts := &fakeAccounts{}
			_, err := NewModerationService(repo, &fakeReports{}).WithAccountDisabler(accounts).DeactivateUser(context.Background(), moderator(t), c.id, c.reason)
			if !errors.Is(err, c.want) || repo.deactivated != 0 || len(accounts.disabled) != 0 {
				t.Fatalf("err = %v (deactivated %d, disabled %v), want %v", err, repo.deactivated, accounts.disabled, c.want)
			}
		})
	}
	repo := &fakeRepository{lockErr: moderation_repository.ErrUserNotFound}
	if _, err := NewModerationService(repo, &fakeReports{}).DeactivateUser(context.Background(), moderator(t), creatorID, "x"); !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("unknown user: err = %v", err)
	}
}

func TestReactivateUser(t *testing.T) {
	repo := &fakeRepository{userTarget: userTarget(t, creatorID, moderation_model.AccountDeactivated, false)}
	accounts := &fakeAccounts{}
	got, err := NewModerationService(repo, &fakeReports{}).WithAccountDisabler(accounts).ReactivateUser(context.Background(), moderator(t), creatorID)
	if err != nil || repo.reactivated != 1 || got.RestoredEvents != 2 || !got.FirebaseSynced || len(accounts.enabled) != 1 {
		t.Fatalf("ReactivateUser = %+v, %v (reactivated %d, enabled %v)", got, err, repo.reactivated, accounts.enabled)
	}

	for name, c := range map[string]struct {
		target moderation_model.UserTarget
		id     string
		want   error
	}{
		"R14 themselves": {userTarget(t, adminID, moderation_model.AccountDeactivated, true), adminID, ErrSelfModeration},
		"active user":    {userTarget(t, creatorID, moderation_model.AccountActive, false), creatorID, ErrUserNotDeactivated},
	} {
		repo := &fakeRepository{userTarget: c.target}
		if _, err := NewModerationService(repo, &fakeReports{}).ReactivateUser(context.Background(), moderator(t), c.id); !errors.Is(err, c.want) || repo.reactivated != 0 {
			t.Errorf("%s: err = %v, want %v", name, err, c.want)
		}
	}
}

func pendingUserReport(t *testing.T, reported moderation_model.UserTarget) moderation_model.ReportTarget {
	return moderation_model.ReportTarget{Type: report_model.TypeUser, State: report_model.StatePending, ReportedUser: reported}
}

func TestResolveReportRules(t *testing.T) {
	ownEvent := moderation_model.ReportTarget{Type: report_model.TypeEvent, State: report_model.StatePending, EventCreator: uuid(t, adminID)}
	cases := []struct {
		name       string
		target     moderation_model.ReportTarget
		decision   string
		resolution string
		want       error
	}{
		{"R15 already resolved", moderation_model.ReportTarget{Type: report_model.TypeUser, State: report_model.StateRejected}, "accept", "x", ErrReportResolved},
		{"R14 report against the moderator", pendingUserReport(t, userTarget(t, adminID, moderation_model.AccountActive, true)), "reject", "x", ErrOwnReport},
		{"R14 report about an event of the moderator", ownEvent, "accept", "x", ErrOwnReport},
		{"accepting deactivates another moderator", pendingUserReport(t, userTarget(t, otherAdminID, moderation_model.AccountActive, true)), "accept", "x", ErrTargetIsAdmin},
		{"invalid decision", pendingUserReport(t, userTarget(t, creatorID, moderation_model.AccountActive, false)), "maybe", "x", ErrInvalidDecision},
		{"without resolution", pendingUserReport(t, userTarget(t, creatorID, moderation_model.AccountActive, false)), "accept", " ", ErrInvalidReason},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo := &fakeRepository{reportTarget: c.target}
			_, err := NewModerationService(repo, &fakeReports{}).ResolveReport(context.Background(), moderator(t), 3, c.decision, c.resolution)
			if !errors.Is(err, c.want) || repo.gotDecision != "" {
				t.Fatalf("err = %v (decision %q), want %v", err, repo.gotDecision, c.want)
			}
		})
	}
	repo := &fakeRepository{lockErr: moderation_repository.ErrReportNotFound}
	if _, err := NewModerationService(repo, &fakeReports{}).ResolveReport(context.Background(), moderator(t), 3, "accept", "x"); !errors.Is(err, ErrReportNotFound) {
		t.Fatalf("unknown report: err = %v", err)
	}
}

func TestResolveReport(t *testing.T) {
	// Rejecting a report about another moderator is allowed: only accepting it would deactivate them
	repo := &fakeRepository{reportTarget: pendingUserReport(t, userTarget(t, otherAdminID, moderation_model.AccountActive, true))}
	got, err := NewModerationService(repo, &fakeReports{}).ResolveReport(context.Background(), moderator(t), 3, "Reject", " sense proves ")
	if err != nil || repo.gotDecision != moderation_model.DecisionReject || repo.gotReason != "sense proves" || got.Report.ID != 3 || got.Deactivation != nil {
		t.Fatalf("ResolveReport = %+v, %v (decision %q, resolution %q)", got, err, repo.gotDecision, repo.gotReason)
	}

	// Accepting a report about a user deactivates them and disables their Firebase account
	repo = &fakeRepository{
		reportTarget: pendingUserReport(t, userTarget(t, creatorID, moderation_model.AccountActive, false)),
		resolveRes:   moderation_repository.ResolveResult{Deactivation: &moderation_repository.DeactivateResult{UserID: uuid(t, creatorID), ReportID: 3, FirebaseUID: "fb-user"}},
	}
	accounts := &fakeAccounts{}
	got, err = NewModerationService(repo, &fakeReports{}).WithAccountDisabler(accounts).ResolveReport(context.Background(), moderator(t), 3, "accept", "insults")
	if err != nil || got.Deactivation == nil || got.Deactivation.ReportID != 3 || !got.Deactivation.FirebaseSynced || len(accounts.disabled) != 1 {
		t.Fatalf("ResolveReport = %+v, %v (disabled %v)", got, err, accounts.disabled)
	}

	// Accepting a report about an event withdraws it
	repo = &fakeRepository{
		reportTarget: moderation_model.ReportTarget{Type: report_model.TypeEvent, State: report_model.StatePending, EventCreator: uuid(t, creatorID)},
		resolveRes:   moderation_repository.ResolveResult{Withdrawal: &moderation_repository.WithdrawResult{EventID: 5, ReportID: 3, NotifiedUsers: 4}},
	}
	got, err = NewModerationService(repo, &fakeReports{}).ResolveReport(context.Background(), moderator(t), 3, "accept", "contingut sexual")
	if err != nil || got.Withdrawal == nil || got.Withdrawal.Event.ID != 5 || got.Withdrawal.ReportID != 3 || got.Withdrawal.NotifiedUsers != 4 {
		t.Fatalf("ResolveReport = %+v, %v", got, err)
	}
}

func TestParseAccountStateAndDecision(t *testing.T) {
	if s, ok := ParseAccountState("deactivated"); !ok || s != moderation_model.AccountDeactivated {
		t.Fatalf("ParseAccountState = %q, %v", s, ok)
	}
	if _, ok := ParseAccountState("banned"); ok {
		t.Fatal("banned is not an account state")
	}
	if d, ok := ParseDecision(" ACCEPT "); !ok || d != moderation_model.DecisionAccept {
		t.Fatalf("ParseDecision = %q, %v", d, ok)
	}
}
