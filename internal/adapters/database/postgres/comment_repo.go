package database

import (
	"context"
	"database/sql"
	"time"

	"1337b04rd/internal/domain"
)

type commentRepo struct {
	db *sql.DB
}

func NewCommentRepo(db *sql.DB) domain.CommentRepository {
	return &commentRepo{db: db}
}

func (r *commentRepo) Save(ctx context.Context, comment *domain.Comment) error {
	query := `
		INSERT INTO comments (text, post_id, parent_comment_id, user_name, user_avatar, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id`
	return r.db.QueryRowContext(
		ctx,
		query,
		comment.Text,
		comment.PostID,
		comment.ParentCommentID,
		comment.UserName,
		comment.UserAvatar,
		comment.CreatedAt,
	).Scan(&comment.ID)
}

func (r *commentRepo) FindByPostID(ctx context.Context, postID int64) ([]*domain.Comment, error) {
	query := `
		SELECT id, text, post_id, parent_comment_id, user_name, user_avatar, created_at
		FROM comments
		WHERE post_id = $1
		ORDER BY created_at ASC`

	rows, err := r.db.QueryContext(ctx, query, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []*domain.Comment
	for rows.Next() {
		var c domain.Comment
		if err := rows.Scan(
			&c.ID,
			&c.Text,
			&c.PostID,
			&c.ParentCommentID,
			&c.UserName,
			&c.UserAvatar,
			&c.CreatedAt,
		); err != nil {
			return nil, err
		}
		comments = append(comments, &c)
	}
	return comments, nil
}

func (r *commentRepo) GetLastCommentTime(ctx context.Context, postID int64) (time.Time, bool, error) {
	query := `
		SELECT created_at
		FROM comments
		WHERE post_id = $1
		ORDER BY created_at DESC
		LIMIT 1`

	var last time.Time
	err := r.db.QueryRowContext(ctx, query, postID).Scan(&last)
	if err == sql.ErrNoRows {
		return time.Time{}, false, nil
	}
	if err != nil {
		return time.Time{}, false, err
	}
	return last, true, nil
}

func (r *commentRepo) UpdateUserName(ctx context.Context, oldName, newName string) error {
	query := `
		UPDATE posts
		SET user_name = $1
		WHERE user_name = $2
	`
	_, err := r.db.ExecContext(ctx, query, newName, oldName)
	return err
}
