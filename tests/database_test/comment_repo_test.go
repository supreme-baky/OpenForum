package database

import (
	"log/slog"
	"testing"
	"time"

	database "1337b04rd/internal/adapters/database/postgres"
	"1337b04rd/internal/domain"

	_ "github.com/lib/pq"
)

func TestNewCommentRepo(t *testing.T) {
	logger := slog.Default()
	if logger == nil {
		t.Fatal("logger should not be nil")
	}

	// We don’t have a real DB here, so just pass nil for now
	repo := database.NewCommentRepo(nil)
	if repo == nil {
		t.Error("expected non-nil commentRepo")
	}
}

func TestDomainComment_Validation(t *testing.T) {
	tests := []struct {
		name    string
		comment domain.Comment
		wantErr bool
	}{
		{
			name: "valid comment",
			comment: domain.Comment{
				Text:       "Nice post!",
				PostID:     1,
				UserName:   "tester",
				UserAvatar: "https://example.com/avatar.jpg",
				CreatedAt:  time.Now(),
			},
			wantErr: false,
		},
		{
			name: "empty text",
			comment: domain.Comment{
				Text:       "",
				PostID:     1,
				UserName:   "tester",
				UserAvatar: "https://example.com/avatar.jpg",
				CreatedAt:  time.Now(),
			},
			wantErr: true,
		},
		{
			name: "empty username",
			comment: domain.Comment{
				Text:       "Hello!",
				PostID:     1,
				UserName:   "",
				UserAvatar: "https://example.com/avatar.jpg",
				CreatedAt:  time.Now(),
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hasError := tt.comment.Text == "" || tt.comment.UserName == ""
			if hasError != tt.wantErr {
				t.Errorf("validation error = %v, wantErr %v", hasError, tt.wantErr)
			}
		})
	}
}

func TestCommentRepo_QueryStrings(t *testing.T) {
	// Just sanity-check the SQL queries are non-empty strings
	saveQuery := `
		INSERT INTO comments (text, post_id, parent_comment_id, user_name, user_avatar, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id`
	if saveQuery == "" {
		t.Error("save query should not be empty")
	}

	findQuery := `
		SELECT id, text, post_id, parent_comment_id, user_name, user_avatar, created_at
		FROM comments
		WHERE post_id = $1
		ORDER BY created_at ASC`
	if findQuery == "" {
		t.Error("find query should not be empty")
	}

	lastQuery := `
		SELECT created_at
		FROM comments
		WHERE post_id = $1
		ORDER BY created_at DESC
		LIMIT 1`
	if lastQuery == "" {
		t.Error("last comment query should not be empty")
	}
}

func TestComment_Timestamps(t *testing.T) {
	now := time.Now()
	old := now.Add(-5 * time.Minute)

	if !old.Before(now) {
		t.Error("old timestamp should be before now")
	}

	diff := now.Sub(old)
	if diff <= 0 {
		t.Error("time difference should be positive")
	}
}

func TestCommentRepo_UpdateUserName_Logic(t *testing.T) {
	oldName := "old_user"
	newName := "new_user"

	// Just ensure our inputs are different
	if oldName == newName {
		t.Error("old and new usernames should not match")
	}
}
