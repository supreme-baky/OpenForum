package service

import (
	"context"
	"errors"
	"time"

	"1337b04rd/internal/domain"
)

type SessionService struct {
	sessionRepo domain.SessionRepository
}

func NewSessionService(sessionRepo domain.SessionRepository) *SessionService {
	return &SessionService{sessionRepo: sessionRepo}
}

// CreateSession saves a new session (used when user logs in)
func (s *SessionService) CreateSession(ctx context.Context, session *domain.Session) error {
	if session == nil || session.Token == "" {
		return errors.New("invalid session")
	}
	// fallback: if expires_at not set, default 24h
	if session.ExpiresAt.IsZero() {
		session.ExpiresAt = time.Now().Add(24 * time.Hour)
	}
	return s.sessionRepo.Save(ctx, session)
}

// GetSession returns session by token
func (s *SessionService) GetSession(ctx context.Context, token string) (*domain.Session, error) {
	if token == "" {
		return nil, errors.New("empty token")
	}
	return s.sessionRepo.FindByToken(ctx, token)
}

// DeleteSession deletes a session by token (used for logout)
func (s *SessionService) DeleteSession(ctx context.Context, token string) error {
	if token == "" {
		return errors.New("empty token")
	}
	return s.sessionRepo.DeleteByToken(ctx, token)
}

// RefreshSession extends expiry time (optional helper)
func (s *SessionService) RefreshSession(ctx context.Context, token string, duration time.Duration) error {
	session, err := s.sessionRepo.FindByToken(ctx, token)
	if err != nil {
		return err
	}
	if session == nil {
		return errors.New("session not found")
	}

	session.ExpiresAt = time.Now().Add(duration)
	return s.sessionRepo.Save(ctx, session)
}
