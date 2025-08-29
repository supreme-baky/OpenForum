package database

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	"1337b04rd/internal/domain"
)

// PostRepository реализует интерфейс domain.PostRepository
type PostRepository struct {
	db     *DB
	logger *slog.Logger
}

// NewPostRepository создает новый экземпляр PostRepository
func NewPostRepository(db *DB, logger *slog.Logger) *PostRepository {
	return &PostRepository{
		db:     db,
		logger: logger,
	}
}

// Save сохраняет пост в базу данных
func (r *PostRepository) Save(ctx context.Context, post *domain.Post) error {
	query := `
		INSERT INTO posts (title, text, user_name, user_avatar, image_url, created_at, updated_at, last_activity, is_archived)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id`

	now := time.Now()
	if post.CreatedAt.IsZero() {
		post.CreatedAt = now
	}
	if post.UpdatedAt.IsZero() {
		post.UpdatedAt = now
	}
	if post.LastActivity.IsZero() {
		post.LastActivity = now
	}

	err := r.db.QueryRowContext(
		ctx, query,
		post.Title, post.Text, post.UserName, post.UserAvatar, post.ImageURL,
		post.CreatedAt, post.UpdatedAt, post.LastActivity, post.IsArchived,
	).Scan(&post.ID)
	if err != nil {
		r.logger.Error("failed to save post",
			slog.String("error", err.Error()),
			slog.String("title", post.Title),
		)
		return fmt.Errorf("failed to save post: %w", err)
	}

	r.logger.Info("post saved successfully",
		slog.Int64("post_id", post.ID),
		slog.String("title", post.Title),
	)

	return nil
}

// FindByID находит пост по ID
func (r *PostRepository) FindByID(ctx context.Context, id int64) (*domain.Post, error) {
	query := `
		SELECT id, title, text, user_name, user_avatar, image_url, 
		       created_at, updated_at, last_activity, is_archived
		FROM posts 
		WHERE id = $1`

	post := &domain.Post{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&post.ID, &post.Title, &post.Text, &post.UserName, &post.UserAvatar,
		&post.ImageURL, &post.CreatedAt, &post.UpdatedAt, &post.LastActivity, &post.IsArchived,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("post with id %d not found", id)
		}
		r.logger.Error("failed to find post by id",
			slog.String("error", err.Error()),
			slog.Int64("post_id", id),
		)
		return nil, fmt.Errorf("failed to find post: %w", err)
	}

	return post, nil
}

// FindAllActive возвращает все активные (не архивированные) посты
func (r *PostRepository) FindAllActive(ctx context.Context) ([]*domain.Post, error) {
	query := `
		SELECT id, title, text, user_name, user_avatar, image_url,
		       created_at, updated_at, last_activity, is_archived
		FROM posts 
		WHERE is_archived = false
		ORDER BY last_activity DESC`

	return r.findPosts(ctx, query)
}

// FindAllArchived возвращает все архивированные посты
func (r *PostRepository) FindAllArchived(ctx context.Context) ([]*domain.Post, error) {
	query := `
		SELECT id, title, text, user_name, user_avatar, image_url,
		       created_at, updated_at, last_activity, is_archived
		FROM posts 
		WHERE is_archived = true
		ORDER BY last_activity DESC`

	return r.findPosts(ctx, query)
}

// GetPostsForCleanup возвращает посты, которые нужно архивировать
func (r *PostRepository) GetPostsForCleanup(ctx context.Context, noCommentsLifetime, withCommentsLifetime time.Duration) ([]*domain.Post, error) {
	query := `
		WITH post_comment_counts AS (
			SELECT p.id, p.title, p.text, p.user_name, p.user_avatar, p.image_url,
			       p.created_at, p.updated_at, p.last_activity, p.is_archived,
			       COUNT(c.id) as comment_count
			FROM posts p
			LEFT JOIN comments c ON p.id = c.post_id
			WHERE p.is_archived = false
			GROUP BY p.id
		)
		SELECT id, title, text, user_name, user_avatar, image_url,
		       created_at, updated_at, last_activity, is_archived
		FROM post_comment_counts
		WHERE 
			(comment_count = 0 AND created_at < $1) OR
			(comment_count > 0 AND last_activity < $2)`

	noCommentsDeadline := time.Now().Add(-noCommentsLifetime)
	withCommentsDeadline := time.Now().Add(-withCommentsLifetime)

	return r.findPosts(ctx, query, noCommentsDeadline, withCommentsDeadline)
}

// DeleteByID удаляет пост по ID (мягкое удаление - архивирование)
func (r *PostRepository) DeleteByID(ctx context.Context, id int64) error {
	query := `UPDATE posts SET is_archived = true, updated_at = $1 WHERE id = $2`

	result, err := r.db.ExecContext(ctx, query, time.Now(), id)
	if err != nil {
		r.logger.Error("failed to archive post",
			slog.String("error", err.Error()),
			slog.Int64("post_id", id),
		)
		return fmt.Errorf("failed to archive post: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("post with id %d not found", id)
	}

	r.logger.Info("post archived successfully", slog.Int64("post_id", id))
	return nil
}

// findPosts вспомогательный метод для выполнения запросов с возвратом списка постов
func (r *PostRepository) findPosts(ctx context.Context, query string, args ...interface{}) ([]*domain.Post, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		r.logger.Error("failed to execute posts query",
			slog.String("error", err.Error()),
			slog.String("query", query),
		)
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}
	defer rows.Close()

	var posts []*domain.Post
	for rows.Next() {
		post := &domain.Post{}
		err := rows.Scan(
			&post.ID, &post.Title, &post.Text, &post.UserName, &post.UserAvatar,
			&post.ImageURL, &post.CreatedAt, &post.UpdatedAt, &post.LastActivity, &post.IsArchived,
		)
		if err != nil {
			r.logger.Error("failed to scan post row", slog.String("error", err.Error()))
			return nil, fmt.Errorf("failed to scan post: %w", err)
		}
		posts = append(posts, post)
	}

	if err = rows.Err(); err != nil {
		r.logger.Error("error iterating over rows", slog.String("error", err.Error()))
		return nil, fmt.Errorf("error iterating over rows: %w", err)
	}

	return posts, nil
}

func (r *PostRepository) UpdateUserName(ctx context.Context, oldName, newName string) error {
	query := `
		UPDATE posts
		SET user_name = $1
		WHERE user_name = $2
	`
	_, err := r.db.ExecContext(ctx, query, newName, oldName)
	return err
}
