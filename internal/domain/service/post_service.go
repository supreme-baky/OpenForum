package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"1337b04rd/internal/domain"
)

type PostService struct {
	postRepo     domain.PostRepository
	commentRepo  domain.CommentRepository
	imageStorage domain.ImageStorage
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
	comments, err := s.commentRepo.FindByPostID(ctx, postID)
	if err != nil {
		return nil, nil, err
	}
	return post, comments, nil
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
func (s *PostService) CleanupExpiredPosts(ctx context.Context) error {
	now := time.Now()
	posts, err := s.postRepo.FindAllActive(ctx)
	if err != nil {
		return err
	}

	for _, p := range posts {
		comments, err := s.commentRepo.FindByPostID(ctx, p.ID)
		if err != nil {
			return err
		}

		if len(comments) == 0 {
			// Delete post if no comments after 10 minutes
			if now.Sub(p.CreatedAt) > 10*time.Minute {
				_ = s.postRepo.DeleteByID(ctx, p.ID)
			}
		} else {
			// Check last comment time
			latest := comments[len(comments)-1].CreatedAt
			if now.Sub(latest) > 15*time.Minute {
				_ = s.postRepo.DeleteByID(ctx, p.ID)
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
