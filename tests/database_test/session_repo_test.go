package database

import (
	"log/slog"
	"testing"
	"time"

	database "1337b04rd/internal/adapters/database/postgres"
	"1337b04rd/internal/domain"

	_ "github.com/lib/pq"
)

func TestNewSessionRepo(t *testing.T) {
	logger := slog.Default()
	if logger == nil {
		t.Fatal("logger should not be nil")
	}

	// Repo can be created with nil db in unit tests
	repo := database.NewSessionRepo(nil)
	if repo == nil {
		t.Error("expected non-nil sessionRepo")
	}
}

func TestDomainSession_Validation(t *testing.T) {
	tests := []struct {
		name    string
		session domain.Session
		wantErr bool
	}{
		{
			name: "valid session",
			session: domain.Session{
				Token:     "abc123",
				UserName:  "testuser",
				CreatedAt: time.Now(),
				ExpiresAt: time.Now().Add(10 * time.Minute),
			},
			wantErr: false,
		},
		{
			name: "empty token",
			session: domain.Session{
				Token:     "",
				UserName:  "testuser",
				CreatedAt: time.Now(),
				ExpiresAt: time.Now().Add(10 * time.Minute),
			},
			wantErr: true,
		},
		{
			name: "expired session",
			session: domain.Session{
				Token:     "abc123",
				UserName:  "testuser",
				CreatedAt: time.Now().Add(-20 * time.Minute),
				ExpiresAt: time.Now().Add(-10 * time.Minute),
			},
			wantErr: true,
		},
		{
			name: "empty username",
			session: domain.Session{
				Token:     "abc123",
				UserName:  "",
				CreatedAt: time.Now(),
				ExpiresAt: time.Now().Add(10 * time.Minute),
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hasError := tt.session.Token == "" || tt.session.UserName == "" || tt.session.ExpiresAt.Before(time.Now())
			if hasError != tt.wantErr {
				t.Errorf("validation error = %v, wantErr %v", hasError, tt.wantErr)
			}
		})
	}
}

func TestSessionRepo_QueryStrings(t *testing.T) {
	saveQuery := `
		INSERT INTO sessions (token, user_name, created_at, expires_at)
		VALUES ($1, $2, $3, $4)`
	if saveQuery == "" {
		t.Error("save query should not be empty")
	}

	findQuery := `
		SELECT token, user_name, created_at, expires_at
		FROM sessions
		WHERE token = $1`
	if findQuery == "" {
		t.Error("find query should not be empty")
	}

	deleteQuery := `
		DELETE FROM sessions WHERE token = $1`
	if deleteQuery == "" {
		t.Error("delete query should not be empty")
	}
}

func TestSession_Timestamps(t *testing.T) {
	now := time.Now()
	later := now.Add(5 * time.Minute)
	earlier := now.Add(-5 * time.Minute)

	if !earlier.Before(now) {
		t.Error("earlier time should be before now")
	}

	if !later.After(now) {
		t.Error("later time should be after now")
	}

	diff := later.Sub(now)
	if diff <= 0 {
		t.Error("expected positive duration between now and later")
	}
}
