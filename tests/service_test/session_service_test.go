package service_test

import (
	"1337b04rd/internal/domain"
	"1337b04rd/internal/domain/service"
	"context"
	"errors"
	"testing"
	"time"
)

// --- Fake SessionRepo for testing ---
type fakeSessionRepo struct {
	sessions map[string]*domain.Session
	saveErr  error
	findErr  error
	delErr   error
}

func newFakeSessionRepo() *fakeSessionRepo {
	return &fakeSessionRepo{sessions: make(map[string]*domain.Session)}
}

func (f *fakeSessionRepo) Save(ctx context.Context, s *domain.Session) error {
	if f.saveErr != nil {
		return f.saveErr
	}
	f.sessions[s.Token] = s
	return nil
}

func (f *fakeSessionRepo) FindByToken(ctx context.Context, token string) (*domain.Session, error) {
	if f.findErr != nil {
		return nil, f.findErr
	}
	return f.sessions[token], nil
}

func (f *fakeSessionRepo) DeleteByToken(ctx context.Context, token string) error {
	if f.delErr != nil {
		return f.delErr
	}
	delete(f.sessions, token)
	return nil
}

// --- Tests ---

func TestCreateSession_SetsDefaultExpiry(t *testing.T) {
	repo := newFakeSessionRepo()
	svc := service.NewSessionService(repo)

	s := &domain.Session{Token: "abc123"}
	err := svc.CreateSession(context.Background(), s)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.ExpiresAt.IsZero() {
		t.Errorf("expected ExpiresAt to be set")
	}
	if repo.sessions["abc123"] == nil {
		t.Errorf("expected session saved in repo")
	}
}

func TestCreateSession_Invalid(t *testing.T) {
	repo := newFakeSessionRepo()
	svc := service.NewSessionService(repo)

	err := svc.CreateSession(context.Background(), nil)
	if err == nil {
		t.Fatal("expected error for nil session")
	}

	err = svc.CreateSession(context.Background(), &domain.Session{})
	if err == nil {
		t.Fatal("expected error for empty token")
	}
}

func TestGetSession(t *testing.T) {
	repo := newFakeSessionRepo()
	svc := service.NewSessionService(repo)

	repo.sessions["t1"] = &domain.Session{Token: "t1"}
	s, err := svc.GetSession(context.Background(), "t1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Token != "t1" {
		t.Errorf("expected token t1, got %s", s.Token)
	}
}

func TestGetSession_EmptyToken(t *testing.T) {
	repo := newFakeSessionRepo()
	svc := service.NewSessionService(repo)

	_, err := svc.GetSession(context.Background(), "")
	if err == nil {
		t.Fatal("expected error for empty token")
	}
}

func TestDeleteSession(t *testing.T) {
	repo := newFakeSessionRepo()
	svc := service.NewSessionService(repo)

	repo.sessions["del"] = &domain.Session{Token: "del"}
	err := svc.DeleteSession(context.Background(), "del")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, ok := repo.sessions["del"]; ok {
		t.Errorf("expected session deleted")
	}
}

func TestDeleteSession_EmptyToken(t *testing.T) {
	repo := newFakeSessionRepo()
	svc := service.NewSessionService(repo)

	err := svc.DeleteSession(context.Background(), "")
	if err == nil {
		t.Fatal("expected error for empty token")
	}
}

func TestRefreshSession(t *testing.T) {
	repo := newFakeSessionRepo()
	svc := service.NewSessionService(repo)

	repo.sessions["tok"] = &domain.Session{Token: "tok"}
	err := svc.RefreshSession(context.Background(), "tok", time.Hour)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	newExpiry := repo.sessions["tok"].ExpiresAt
	if time.Until(newExpiry) < 59*time.Minute {
		t.Errorf("expected expiry extended, got %v", newExpiry)
	}
}

func TestRefreshSession_NotFound(t *testing.T) {
	repo := newFakeSessionRepo()
	svc := service.NewSessionService(repo)

	err := svc.RefreshSession(context.Background(), "missing", time.Hour)
	if err == nil {
		t.Fatal("expected error for missing session")
	}
}

func TestRefreshSession_RepoError(t *testing.T) {
	repo := newFakeSessionRepo()
	repo.findErr = errors.New("db fail")
	svc := service.NewSessionService(repo)

	err := svc.RefreshSession(context.Background(), "tok", time.Hour)
	if err == nil {
		t.Fatal("expected error for repo failure")
	}
}
