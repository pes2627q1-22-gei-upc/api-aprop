package postgres

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"api-aprop/internal/drivers/postgres_driver"
	"api-aprop/internal/models/event_model"
	"api-aprop/internal/repositories/postgres/sqlc"
	"api-aprop/migrations"
)

// newIntegrationDB creates an empty database in the server of TEST_POSTGRES_URL, applies every migration and drops it
// when the test ends. Each test gets its own database, so it does not interfere with the other integration tests that
// share the server. It skips the test when TEST_POSTGRES_URL is not set (the CI sets it).
func newIntegrationDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	connStr := os.Getenv("TEST_POSTGRES_URL")
	if connStr == "" {
		t.Skip("TEST_POSTGRES_URL not set")
	}
	ctx := context.Background()

	server, err := pgxpool.New(ctx, connStr)
	if err != nil {
		t.Fatalf("connect to the test server: %v", err)
	}
	t.Cleanup(server.Close)
	name := fmt.Sprintf("aprop_it_%d", time.Now().UnixNano())
	if _, err := server.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatalf("create database %s: %v", name, err)
	}
	t.Cleanup(func() {
		if _, err := server.Exec(context.Background(), "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)"); err != nil {
			t.Logf("drop database %s: %v", name, err)
		}
	})

	dbURL, err := url.Parse(connStr)
	if err != nil {
		t.Fatalf("parse TEST_POSTGRES_URL: %v", err)
	}
	dbURL.Path = "/" + name
	driver := postgres_driver.New()
	if err := driver.Connect(dbURL.String(), ctx); err != nil {
		t.Fatalf("connect to %s: %v", name, err)
	}
	t.Cleanup(driver.Close)
	if err := driver.MigrateFS(migrations.EmbedFS, dbURL.String()); err != nil {
		t.Fatalf("migrate %s: %v", name, err)
	}
	return driver.Pool()
}

// createTestUser inserts an Active user like POST /auth/sync does and returns its ID.
func createTestUser(t *testing.T, pool *pgxpool.Pool, username string) pgtype.UUID {
	t.Helper()
	user, err := sqlc.New(pool).CreateUser(context.Background(), sqlc.CreateUserParams{
		FirebaseUid: "firebase-" + username,
		Username:    username,
		Email:       toText(username + "@aprop.cat"),
	})
	if err != nil {
		t.Fatalf("create user %s: %v", username, err)
	}
	return user.ID
}

// createTestEvent stores an event created by creator (unofficial) or an official one when creator is not valid.
func createTestEvent(t *testing.T, pool *pgxpool.Pool, title string, creator pgtype.UUID) int {
	t.Helper()
	now := time.Now()
	seven_day := time.Now().AddDate(0, 0, 7)
	e := event_model.Event{
		Title:       title,
		Description: "Descripció de " + title,
		StartDate:   &seven_day,
		Creator:     creator,
		DateCreated: &now,
	}
	official := !creator.Valid
	if official {
		e.Code = time.Now().UnixNano()
	}
	created, err := NewEventRepository(pool).Create(e, official, nil)
	if err != nil {
		t.Fatalf("create event %s: %v", title, err)
	}
	return created.ID
}
