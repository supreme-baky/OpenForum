package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"time"

	"1337b04rd/internal/domain"
)

type PostService struct {
	postRepo     domain.PostRepository
	commentRepo  domain.CommentRepository
	imageStorage domain.ImageStorage
	logger       *slog.Logger
}

func NewPostService(
	postRepo domain.PostRepository,
	commentRepo domain.CommentRepository,
	imageStorage domain.ImageStorage,
) *PostService {
	return &PostService{
		postRepo:     postRepo,
		commentRepo:  commentRepo,
		imageStorage: imageStorage,
		logger:       slog.Default(),
	}
}

// Create new post
func (s *PostService) CreatePost(ctx context.Context, post *domain.Post) error {
	post.CreatedAt = time.Now()
	post.UpdatedAt = time.Now()
	return s.postRepo.Save(ctx, post)
}

// Get a post + its comments
func (s *PostService) GetPostWithComments(ctx context.Context, postID int64) (*domain.Post, []*domain.Comment, error) {
	post, err := s.postRepo.FindByID(ctx, postID)
	if err != nil {
		return nil, nil, err
	}
	if post == nil {
		return nil, nil, nil
	}

	allComments, err := s.commentRepo.FindByPostID(ctx, postID)
	if err != nil {
		return nil, nil, err
	}

	// Structure comments into a nested hierarchy
	topLevelComments := make([]*domain.Comment, 0)
	commentMap := make(map[int64]*domain.Comment)

	// First pass: create map of all comments
	for _, comment := range allComments {
		commentMap[comment.ID] = comment
		comment.Replies = make([]*domain.Comment, 0) // Initialize replies slice
	}

	// Second pass: organize into hierarchy
	for _, comment := range allComments {
		if comment.ParentCommentID == nil {
			// This is a top-level comment
			topLevelComments = append(topLevelComments, comment)
		} else {
			// This is a reply
			if parent, exists := commentMap[*comment.ParentCommentID]; exists {
				parent.Replies = append(parent.Replies, comment)
			}
		}
	}

	return post, topLevelComments, nil
}

// Replace username everywhere (posts + comments)
func (s *PostService) UpdateUserName(ctx context.Context, oldName, newName string) error {
	if oldName == "" || newName == "" {
		return errors.New("invalid name update")
	}
	// Update across posts
	if err := s.postRepo.UpdateUserName(ctx, oldName, newName); err != nil {
		return err
	}
	// Update across comments
	if err := s.commentRepo.UpdateUserName(ctx, oldName, newName); err != nil {
		return err
	}
	return nil
}

// Delete old posts according to rules
func (s *PostService) CleanupExpiredPosts(ctx context.Context, noCommentsLifetime, withCommentsLifetime time.Duration) error {
	s.logger.Debug("starting cleanup process",
		"no_comments_lifetime", noCommentsLifetime.String(),
		"with_comments_lifetime", withCommentsLifetime.String())

	log.Println()
	now := time.Now()
	posts, err := s.postRepo.FindAllActive(ctx)
	if err != nil {
		return fmt.Errorf("failed to get active posts: %w", err)
	}

	s.logger.Debug("found active posts for cleanup", "count", len(posts))

	for _, p := range posts {
		shouldArchive := false
		reason := ""

		comments, err := s.commentRepo.FindByPostID(ctx, p.ID)
		if err != nil {
			s.logger.Error("failed to get comments for post", "post_id", p.ID, "err", err)
			continue
		}

		if len(comments) == 0 {
			// Delete post if no comments after 10 minutes
			if now.Sub(p.CreatedAt) > noCommentsLifetime {
				shouldArchive = true
				reason = fmt.Sprintf("no comments for %v", now.Sub(p.CreatedAt))
			}
		} else {
			// Check last comment time
			var latestCommentTime time.Time
			for _, comment := range comments {
				if comment.CreatedAt.After(latestCommentTime) {
					latestCommentTime = comment.CreatedAt
				}
			}

			// Check if the last activity (latest comment) is older than withCommentsLifetime
			if now.Sub(latestCommentTime) >= withCommentsLifetime {
				shouldArchive = true
				reason = fmt.Sprintf("last comment %v ago", now.Sub(latestCommentTime))
			}
		}

		if shouldArchive {
			s.logger.Info("archiving post due to inactivity",
				"post_id", p.ID,
				"title", p.Title,
				"reason", reason,
				"comment_count", len(comments))

			if err := s.ArchivePost(ctx, p.ID); err != nil {
				s.logger.Error("failed to archive post", "post_id", p.ID, "err", err)
			}
		}
	}
	return nil
}

// Create comment (on post or reply to another comment)
func (s *PostService) CreateComment(ctx context.Context, comment *domain.Comment) error {
	comment.CreatedAt = time.Now()
	return s.commentRepo.Save(ctx, comment)
}

// Get comments for post
func (s *PostService) GetCommentsByPost(ctx context.Context, postID int64) ([]*domain.Comment, error) {
	return s.commentRepo.FindByPostID(ctx, postID)
}

func (s *PostService) GetAllActivePosts(ctx context.Context) ([]*domain.Post, error) {
	return s.postRepo.FindAllActive(ctx)
}

func (s *PostService) GetAllArchivedPosts(ctx context.Context) ([]*domain.Post, error) {
	return s.postRepo.FindAllArchived(ctx)
}

func (s *PostService) GetPostByID(ctx context.Context, id int64) (*domain.Post, error) {
	return s.postRepo.FindByID(ctx, id)
}

func (s *PostService) UploadImage(ctx context.Context, filename string, fileData []byte) (string, error) {
	// Generate unique filename to avoid conflicts
	uniqueFilename := fmt.Sprintf("%d_%s", time.Now().Unix(), filename)

	// Use ImageStorage interface (will be injected as S3 adapter)
	return s.imageStorage.Upload(ctx, s.imageStorage.GetPostImagesBucket(), uniqueFilename, fileData)
}

// ArchivePost marks a post as archived (moves from catalog to archive)
func (s *PostService) ArchivePost(ctx context.Context, postID int64) error {
	// First get the post
	post, err := s.postRepo.FindByID(ctx, postID)
	if err != nil {
		return fmt.Errorf("failed to find post %d: %w", postID, err)
	}
	if post == nil {
		return fmt.Errorf("post %d not found", postID)
	}

	// Mark as archived
	post.IsArchived = true
	post.UpdatedAt = time.Now()

	// Update in database
	if err := s.postRepo.Save(ctx, post); err != nil {
		return fmt.Errorf("failed to archive post %d: %w", postID, err)
	}

	return nil
}
