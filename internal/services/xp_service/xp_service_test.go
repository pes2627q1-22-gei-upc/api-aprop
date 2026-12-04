package xp_service

import (
	"context"
	"testing"

	"api-aprop/internal/models/xp_model"
)

const testUserID = "3f2504e0-4f89-11d3-9a0c-0305e82c3301"

type fakeRepository struct {
	err     error
	summary xp_model.Summary
	gains   []xp_model.Gain
	total   int
	limit   int
	offset  int
}

func (f *fakeRepository) GetSummary(_ context.Context, _ string) (xp_model.Summary, error) {
	return f.summary, f.err
}
func (f *fakeRepository) List(_ context.Context, _ string, limit, offset int) ([]xp_model.Gain, int, error) {
	f.limit, f.offset = limit, offset
	return f.gains, f.total, f.err
}

func TestListXPGainsPagination(t *testing.T) {
	repo := &fakeRepository{gains: []xp_model.Gain{{Points: 10}}, total: 3}
	svc := New(repo)
	page, err := svc.ListXPGains(context.Background(), testUserID, 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	if repo.limit != 2 || repo.offset != 2 || page.Total != 3 || page.PageNum != 1 {
		t.Fatalf("unexpected page: %#v", page)
	}
	if _, err := svc.ListXPGains(context.Background(), testUserID, -1, 20); err == nil {
		t.Fatal("expected invalid pagination error")
	}
}
