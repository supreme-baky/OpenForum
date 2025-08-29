package database

import (
	"context"
	"database/sql"

	"1337b04rd/internal/domain"
)

type sessionRepo struct {
	db *sql.DB
}

func NewSessionRepo(db *sql.DB) domain.SessionRepository {
	return &sessionRepo{db: db}
}

func (r *sessionRepo) Save(ctx context.Context, session *domain.Session) error {
	query := `
		INSERT INTO sessions (token, user_name, user_avatar, custom_name, created_at, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := r.db.ExecContext(
		ctx,
		query,
		session.Token,
		session.UserName,
		session.UserAvatar,
		session.CustomName,
		session.CreatedAt,
		session.ExpiresAt,
	)
	return err
}

func (r *sessionRepo) FindByToken(ctx context.Context, token string) (*domain.Session, error) {
	query := `
		SELECT token, user_name, user_avatar, custom_name, created_at, expires_at
		FROM sessions
		WHERE token = $1`

	var s domain.Session
	err := r.db.QueryRowContext(ctx, query, token).Scan(
		&s.Token,
		&s.UserName,
		&s.UserAvatar,
		&s.CustomName,
		&s.CreatedAt,
		&s.ExpiresAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *sessionRepo) DeleteByToken(ctx context.Context, token string) error {
	query := `DELETE FROM sessions WHERE token = $1`
	_, err := r.db.ExecContext(ctx, query, token)
	return err
}
