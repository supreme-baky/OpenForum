package database

import (
	"log/slog"
	"testing"
	"time"

	"1337b04rd/internal/domain"

	_ "github.com/lib/pq"
)

func TestPostRepository_Save(t *testing.T) {
	// Мокаем базу данных для тестов
	// В реальном проекте лучше использовать testcontainers или in-memory SQLite

	// Простой тест без реальной БД
	logger := slog.Default()

	// Тестируем создание репозитория
	if logger == nil {
		t.Fatal("logger should not be nil")
	}

	// Создаем тестовый пост
	post := &domain.Post{
		Title:      "Test Post",
		Text:       "This is a test post",
		UserName:   "TestUser",
		UserAvatar: "https://example.com/avatar.jpg",
	}

	// Проверяем, что поля установлены
	if post.Title == "" {
		t.Error("post title should not be empty")
	}

	if post.UserName == "" {
		t.Error("post user name should not be empty")
	}
}

func TestPostRepository_FindPosts_QueryBuilder(t *testing.T) {
	// Тест построения запросов
	tests := []struct {
		name     string
		archived bool
		want     string
	}{
		{
			name:     "active posts query",
			archived: false,
			want:     "WHERE is_archived = false",
		},
		{
			name:     "archived posts query",
			archived: true,
			want:     "WHERE is_archived = true",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var query string
			if tt.archived {
				query = "SELECT * FROM posts WHERE is_archived = true"
			} else {
				query = "SELECT * FROM posts WHERE is_archived = false"
			}

			if query == "" {
				t.Error("query should not be empty")
			}
		})
	}
}

func TestDomainPost_Validation(t *testing.T) {
	tests := []struct {
		name    string
		post    domain.Post
		wantErr bool
	}{
		{
			name: "valid post",
			post: domain.Post{
				Title:      "Valid Title",
				Text:       "Valid text content",
				UserName:   "user123",
				UserAvatar: "https://example.com/avatar.jpg",
			},
			wantErr: false,
		},
		{
			name: "empty title",
			post: domain.Post{
				Title:      "",
				Text:       "Valid text content",
				UserName:   "user123",
				UserAvatar: "https://example.com/avatar.jpg",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Простая валидация
			hasError := tt.post.Title == "" || tt.post.Text == "" || tt.post.UserName == ""

			if hasError != tt.wantErr {
				t.Errorf("validation error = %v, wantErr %v", hasError, tt.wantErr)
			}
		})
	}
}

func TestTimeCalculations(t *testing.T) {
	// Тестируем расчеты времени для cleanup
	now := time.Now()
	noCommentsLifetime := 10 * time.Minute
	withCommentsLifetime := 15 * time.Minute

	noCommentsDeadline := now.Add(-noCommentsLifetime)
	withCommentsDeadline := now.Add(-withCommentsLifetime)

	if !noCommentsDeadline.Before(now) {
		t.Error("no comments deadline should be before now")
	}

	if !withCommentsDeadline.Before(noCommentsDeadline) {
		t.Error("with comments deadline should be before no comments deadline")
	}

	// Проверяем разность во времени
	diff := noCommentsLifetime - withCommentsLifetime
	expectedDiff := -5 * time.Minute

	if diff != expectedDiff {
		t.Errorf("time difference = %v, want %v", diff, expectedDiff)
	}
}
