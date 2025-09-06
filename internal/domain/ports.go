package domain

import (
	"context"
	"time"
)

// PostRepository определяет контракт для работы с хранилищем постов.
// Любая база данных (PostgreSQL, SQLite, in-memory mock) должна реализовать этот интерфейс.
type PostRepository interface {
	Save(ctx context.Context, post *Post) error
	FindByID(ctx context.Context, id int64) (*Post, error)
	FindAllActive(ctx context.Context) ([]*Post, error)
	FindAllArchived(ctx context.Context) ([]*Post, error)
	GetPostsForCleanup(ctx context.Context, noCommentsLifetime, withCommentsLifetime time.Duration) ([]*Post, error)
	DeleteByID(ctx context.Context, id int64) error
	UpdateUserName(ctx context.Context, oldName, newName string) error
}

// CommentRepository определяет контракт для работы с хранилищем комментариев.
type CommentRepository interface {
	Save(ctx context.Context, comment *Comment) error
	FindByPostID(ctx context.Context, postID int64) ([]*Comment, error)
	GetLastCommentTime(ctx context.Context, postID int64) (time.Time, bool, error)
	UpdateUserName(ctx context.Context, oldName, newName string) error
}

// SessionRepository определяет контракт для работы с хранилищем сессий.
type SessionRepository interface {
	Save(ctx context.Context, session *Session) error
	FindByToken(ctx context.Context, token string) (*Session, error)
	DeleteByToken(ctx context.Context, token string) error
	GetUsedAvatars(ctx context.Context) (map[string]bool, error)
}

// ImageStorage определяет контракт для работы с файловым хранилищем (S3, MinIO).
type ImageStorage interface {
	// Upload uploads a file to the specified bucket and returns public URL
	Upload(ctx context.Context, bucketName string, fileName string, fileData []byte) (string, error)
	// Delete removes a file from storage
	Delete(ctx context.Context, bucketName string, fileName string) error
	// Health checks storage availability
	Health(ctx context.Context) error
	// GetPostImagesBucket returns the bucket name for post images
	GetPostImagesBucket() string
	// GetCommentImagesBucket returns the bucket name for comment images
	GetCommentImagesBucket() string
}

// AvatarProvider определяет контракт для получения аватарок из внешнего источника.
type AvatarProvider interface {
	GetRandomIdentity(ctx context.Context) (*UserIdentity, error)
	GetUniqueIdentity(ctx context.Context, usedAvatars map[string]bool) (*UserIdentity, error)
	GetTotalCharacters(ctx context.Context) (int, error)
	Health(ctx context.Context) error
}
