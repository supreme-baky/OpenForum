package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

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

func (r *sessionRepo) GetUsedAvatars(ctx context.Context) (map[string]bool, error) {
	query := `
		SELECT DISTINCT user_avatar 
		FROM sessions 
		WHERE expires_at > $1 AND user_avatar != ''
	`

	rows, err := r.db.QueryContext(ctx, query, time.Now())
	if err != nil {
		return nil, fmt.Errorf("failed to query used avatars: %w", err)
	}
	defer rows.Close()

	usedAvatars := make(map[string]bool)
	for rows.Next() {
		var avatar string
		if err := rows.Scan(&avatar); err != nil {
			return nil, fmt.Errorf("failed to scan avatar: %w", err)
		}
		usedAvatars[avatar] = true
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	return usedAvatars, nil
}
