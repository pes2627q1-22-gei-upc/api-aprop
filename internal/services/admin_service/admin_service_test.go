package admin_service

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"api-aprop/internal/models/admin_model"
	"api-aprop/internal/repositories/admin_repository"
)

const adminID = "3f2504e0-4f89-11d3-9a0c-0305e82c3301"

type fakeRepository struct {
	admin admin_model.Admin
	err   error
	got   pgtype.UUID
}

func (f *fakeRepository) GetAdminCandidate(_ context.Context, id pgtype.UUID) (admin_model.Admin, error) {
	f.got = id
	return f.admin, f.err
}

func TestAuthorize(t *testing.T) {
	active := admin_model.Admin{Username: "mod", IsAdmin: true, AccountState: admin_model.AccountStateActive}
	cases := []struct {
		name    string
		userID  string
		admin   admin_model.Admin
		repoErr error
		wantErr error
	}{
		{"active moderator", adminID, active, nil, nil},
		{"user without the role", adminID, admin_model.Admin{AccountState: admin_model.AccountStateActive}, nil, ErrNotAdmin},
		{"deactivated moderator", adminID, admin_model.Admin{IsAdmin: true, AccountState: "Deactivated"}, nil, ErrAccountNotActive},
		{"deactivated user without the role is only told it is not an admin", adminID, admin_model.Admin{AccountState: "Deactivated"}, nil, ErrNotAdmin},
		{"unknown user", adminID, admin_model.Admin{}, admin_repository.ErrUserNotFound, ErrUserNotFound},
		{"invalid id", "not-a-uuid", active, nil, ErrInvalidUserID},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo := &fakeRepository{admin: c.admin, err: c.repoErr}
			got, err := NewAdminService(repo).Authorize(context.Background(), c.userID)
			if !errors.Is(err, c.wantErr) {
				t.Fatalf("err = %v, want %v", err, c.wantErr)
			}
			if c.wantErr == nil && got.Username != "mod" {
				t.Fatalf("admin = %+v", got)
			}
		})
	}
}

func TestAuthorizeRepositoryErrorIsNotHidden(t *testing.T) {
	boom := errors.New("db down")
	_, err := NewAdminService(&fakeRepository{err: boom}).Authorize(context.Background(), adminID)
	if !errors.Is(err, boom) || errors.Is(err, ErrNotAdmin) {
		t.Fatalf("err = %v, want the repository error", err)
	}
}
