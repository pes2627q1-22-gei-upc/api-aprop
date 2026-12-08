package moderation_service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"api-aprop/internal/models/admin_model"
	"api-aprop/internal/models/event_model"
	"api-aprop/internal/models/moderation_model"
	"api-aprop/internal/models/report_model"
	"api-aprop/internal/models/user_model"
	"api-aprop/internal/repositories/moderation_repository"
)

const (
	adminID   = "3f2504e0-4f89-11d3-9a0c-0305e82c3301"
	creatorID = "7c9e6679-7425-40de-944b-e07fc1f90ae7"
)

type fakeRepository struct {
	target      moderation_model.ReviewTarget
	lockErr     error
	approved    int
	withdrawn   int
	gotReason   string
	gotFilter   moderation_model.EventFilter
	withdrawRes moderation_repository.WithdrawResult
	scanErr     error
	gotImage    string
	gotScan     moderation_model.ImageModeration
	scanned     int
	// Users and reports
	userTarget   moderation_model.UserTarget
	reportTarget moderation_model.ReportTarget
	deactivated  int
	reactivated  int
	gotDecision  string
	resolveRes   moderation_repository.ResolveResult
}

func (f *fakeRepository) ListUsers(context.Context, moderation_model.UserFilter) ([]moderation_model.User, int64, error) {
	return nil, 0, nil
}

func (f *fakeRepository) GetUser(_ context.Context, id pgtype.UUID) (moderation_model.User, error) {
	if f.lockErr != nil {
		return moderation_model.User{}, f.lockErr
	}
	return moderation_model.User{UserSummary: user_model.UserSummary{ID: id}, AccountState: moderation_model.AccountDeactivated}, nil
}

func (f *fakeRepository) DeactivateUser(_ context.Context, id, _ pgtype.UUID, reason string, check moderation_repository.UserCheckFunc) (moderation_repository.DeactivateResult, error) {
	if f.lockErr != nil {
		return moderation_repository.DeactivateResult{}, f.lockErr
	}
	if err := check(f.userTarget); err != nil {
		return moderation_repository.DeactivateResult{}, err
	}
	f.deactivated++
	f.gotReason = reason
	return moderation_repository.DeactivateResult{UserID: id, ReportID: 11, WithdrawnEvents: 2, FirebaseUID: f.userTarget.FirebaseUID}, nil
}

func (f *fakeRepository) ReactivateUser(_ context.Context, _, _ pgtype.UUID, check moderation_repository.UserCheckFunc) (moderation_repository.ReactivateResult, error) {
	if f.lockErr != nil {
		return moderation_repository.ReactivateResult{}, f.lockErr
	}
	if err := check(f.userTarget); err != nil {
		return moderation_repository.ReactivateResult{}, err
	}
	f.reactivated++
	return moderation_repository.ReactivateResult{RestoredEvents: 2, FirebaseUID: f.userTarget.FirebaseUID}, nil
}

func (f *fakeRepository) ResolveReport(_ context.Context, _ int, _ pgtype.UUID, decision, resolution string, check moderation_repository.ReportCheckFunc) (moderation_repository.ResolveResult, error) {
	if f.lockErr != nil {
		return moderation_repository.ResolveResult{}, f.lockErr
	}
	if err := check(f.reportTarget); err != nil {
		return moderation_repository.ResolveResult{}, err
	}
	f.gotDecision, f.gotReason = decision, resolution
	return f.resolveRes, nil
}

func (f *fakeRepository) SetTextModeration(context.Context, int, moderation_model.TextModeration) error {
	return nil
}

func (f *fakeRepository) ListUncheckedTexts(context.Context, int) ([]moderation_model.EventText, error) {
	return nil, nil
}

func (f *fakeRepository) SetImageModeration(_ context.Context, _ int, _ pgtype.UUID, image string, result moderation_model.ImageModeration, check moderation_repository.CheckFunc) error {
	if f.lockErr != nil {
		return f.lockErr
	}
	if err := check(f.target); err != nil {
		return err
	}
	if f.scanErr != nil {
		return f.scanErr
	}
	f.scanned++
	f.gotImage, f.gotScan = image, result
	return nil
}

func (f *fakeRepository) ListUnofficialEvents(_ context.Context, filter moderation_model.EventFilter) ([]moderation_model.UnofficialEvent, int64, int64, error) {
	f.gotFilter = filter
	return nil, 0, 3, nil
}

func (f *fakeRepository) GetUnofficialEvent(_ context.Context, id int) (moderation_model.UnofficialEvent, error) {
	if f.lockErr != nil {
		return moderation_model.UnofficialEvent{}, f.lockErr
	}
	return moderation_model.UnofficialEvent{ID: id, ReviewStatus: moderation_model.ReviewApproved}, nil
}

func (f *fakeRepository) ApproveEvent(_ context.Context, _ int, _ pgtype.UUID, check moderation_repository.CheckFunc) error {
	if f.lockErr != nil {
		return f.lockErr
	}
	if err := check(f.target); err != nil {
		return err
	}
	f.approved++
	return nil
}

func (f *fakeRepository) WithdrawEvent(_ context.Context, _ int, _ pgtype.UUID, reason string, check moderation_repository.CheckFunc) (moderation_repository.WithdrawResult, error) {
	if f.lockErr != nil {
		return moderation_repository.WithdrawResult{}, f.lockErr
	}
	if err := check(f.target); err != nil {
		return moderation_repository.WithdrawResult{}, err
	}
	f.withdrawn++
	f.gotReason = reason
	return f.withdrawRes, nil
}

type fakeReports struct{ filter report_model.Filter }

func (f *fakeReports) GetReport(_ context.Context, id int) (report_model.Report, error) {
	return report_model.Report{ID: id, State: report_model.StateAccepted}, nil
}

func (f *fakeReports) ListReports(_ context.Context, filter report_model.Filter) (report_model.Page, error) {
	f.filter = filter
	return report_model.Page{Reports: []report_model.Report{{ID: 1}}}, nil
}

func uuid(t *testing.T, id string) pgtype.UUID {
	t.Helper()
	uid, err := user_model.ParseID(id)
	if err != nil {
		t.Fatal(err)
	}
	return uid
}

func moderator(t *testing.T) admin_model.Admin {
	return admin_model.Admin{ID: uuid(t, adminID), IsAdmin: true, AccountState: admin_model.AccountStateActive}
}

func activeEvent(t *testing.T, creator string) moderation_model.ReviewTarget {
	return moderation_model.ReviewTarget{Creator: uuid(t, creator), State: event_model.UnofficialStateActive, ReviewStatus: moderation_model.ReviewPending}
}

func TestR14_ModeratorCannotApproveOwnEvent(t *testing.T) {
	repo := &fakeRepository{target: activeEvent(t, adminID)}
	_, err := NewModerationService(repo, &fakeReports{}).ApproveEvent(context.Background(), moderator(t), 5)
	if !errors.Is(err, ErrOwnEvent) || repo.approved != 0 {
		t.Fatalf("err = %v, approved = %d; want ErrOwnEvent", err, repo.approved)
	}
}

func TestR14_ModeratorCannotWithdrawOwnEvent(t *testing.T) {
	repo := &fakeRepository{target: activeEvent(t, adminID)}
	_, err := NewModerationService(repo, &fakeReports{}).WithdrawEvent(context.Background(), moderator(t), 5, "spam")
	if !errors.Is(err, ErrOwnEvent) || repo.withdrawn != 0 {
		t.Fatalf("err = %v, withdrawn = %d; want ErrOwnEvent", err, repo.withdrawn)
	}
}

func TestR7_OfficialEventsCannotBeWithdrawn(t *testing.T) {
	repo := &fakeRepository{lockErr: moderation_repository.ErrNotUnofficial}
	_, err := NewModerationService(repo, &fakeReports{}).WithdrawEvent(context.Background(), moderator(t), 5, "spam")
	if !errors.Is(err, ErrNotUnofficial) {
		t.Fatalf("err = %v, want ErrNotUnofficial", err)
	}
}

func TestApproveEvent(t *testing.T) {
	withdrawn := activeEvent(t, creatorID)
	withdrawn.State = event_model.UnofficialStateWithdrawn
	withdrawn.ReviewStatus = moderation_model.ReviewWithdrawn
	cancelled := activeEvent(t, creatorID)
	cancelled.State = event_model.UnofficialStateCancelled
	cases := []struct {
		name    string
		target  moderation_model.ReviewTarget
		lockErr error
		id      int
		wantErr error
	}{
		{"pending event", activeEvent(t, creatorID), nil, 5, nil},
		{"cancelled event can be reviewed", cancelled, nil, 5, nil},
		{"withdrawn event", withdrawn, nil, 5, ErrEventWithdrawn},
		{"unknown event", moderation_model.ReviewTarget{}, moderation_repository.ErrEventNotFound, 5, ErrEventNotFound},
		{"invalid id", activeEvent(t, creatorID), nil, 0, ErrInvalidEventID},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo := &fakeRepository{target: c.target, lockErr: c.lockErr}
			got, err := NewModerationService(repo, &fakeReports{}).ApproveEvent(context.Background(), moderator(t), c.id)
			if !errors.Is(err, c.wantErr) {
				t.Fatalf("err = %v, want %v", err, c.wantErr)
			}
			if c.wantErr == nil && (repo.approved != 1 || got.ID != c.id) {
				t.Fatalf("approved = %d, event = %+v", repo.approved, got)
			}
		})
	}
}

func TestWithdrawEvent(t *testing.T) {
	withdrawn := activeEvent(t, creatorID)
	withdrawn.State = event_model.UnofficialStateWithdrawn
	cases := []struct {
		name    string
		target  moderation_model.ReviewTarget
		reason  string
		wantErr error
	}{
		{"active event", activeEvent(t, creatorID), "  imatge sexual  ", nil},
		{"already withdrawn", withdrawn, "spam", ErrEventWithdrawn},
		{"empty reason", activeEvent(t, creatorID), " ", ErrInvalidReason},
		{"reason too long", activeEvent(t, creatorID), strings.Repeat("a", MaxReasonLength+1), ErrInvalidReason},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo := &fakeRepository{target: c.target, withdrawRes: moderation_repository.WithdrawResult{ReportID: 9, NotifiedUsers: 4}}
			got, err := NewModerationService(repo, &fakeReports{}).WithdrawEvent(context.Background(), moderator(t), 5, c.reason)
			if !errors.Is(err, c.wantErr) {
				t.Fatalf("err = %v, want %v", err, c.wantErr)
			}
			if c.wantErr == nil && (got.ReportID != 9 || got.NotifiedUsers != 4 || got.Event.ID != 5 || repo.gotReason != "imatge sexual") {
				t.Fatalf("withdrawal = %+v, reason %q", got, repo.gotReason)
			}
		})
	}
}

func TestListUnofficialEvents(t *testing.T) {
	repo := &fakeRepository{}
	page, err := NewModerationService(repo, &fakeReports{}).ListUnofficialEvents(context.Background(), moderation_model.EventFilter{ReviewStatus: moderation_model.ReviewPending, Query: "  festa "})
	if err != nil {
		t.Fatal(err)
	}
	if page.PendingCount != 3 || page.PageSize != DefaultPageSize || page.Events == nil || repo.gotFilter.Query != "festa" {
		t.Fatalf("page = %+v, filter = %+v", page, repo.gotFilter)
	}
	for _, filter := range []moderation_model.EventFilter{
		{PageSize: MaxPageSize + 1}, {PageNum: -1}, {ReviewStatus: "Rejected"}, {Query: strings.Repeat("a", MaxQueryLength+1)},
	} {
		if _, err := NewModerationService(repo, &fakeReports{}).ListUnofficialEvents(context.Background(), filter); !errors.Is(err, ErrInvalidFilter) {
			t.Fatalf("filter %+v: err = %v", filter, err)
		}
	}
}

func TestGetUnofficialEventIncludesItsReports(t *testing.T) {
	reports := &fakeReports{}
	got, err := NewModerationService(&fakeRepository{}, reports).GetUnofficialEvent(context.Background(), 5)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != 5 || len(got.Reports) != 1 || reports.filter.EventID != 5 {
		t.Fatalf("detail = %+v, report filter = %+v", got, reports.filter)
	}
}
