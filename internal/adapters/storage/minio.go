package storage

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"1337b04rd/config"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type MinioClient interface {
	PutObject(ctx context.Context, bucketName, objectName string,
		reader *bytes.Reader, objectSize int64, opts minio.PutObjectOptions) (minio.UploadInfo, error)

	RemoveObject(ctx context.Context, bucketName, objectName string,
		opts minio.RemoveObjectOptions) error

	BucketExists(ctx context.Context, bucketName string) (bool, error)

	MakeBucket(ctx context.Context, bucketName string, opts minio.MakeBucketOptions) error
}

// S3Storage implements domain.ImageStorage interface
type S3Storage struct {
	client1 MinioClient
	client  *minio.Client
	config  *config.S3Config
	logger  *slog.Logger
}

// NewS3Storage creates new S3Storage instance
func NewS3Storage(cfg *config.S3Config, logger *slog.Logger) (*S3Storage, error) {
	// Create MinIO client
	client, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.UseSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create MinIO client: %w", err)
	}

	storage := &S3Storage{
		client: client,
		config: cfg,
		logger: logger,
	}

	// Ensure buckets exist
	if err := storage.ensureBucketsExist(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to ensure buckets exist: %w", err)
	}

	return storage, nil
}

// Upload uploads file to specified bucket
func (s *S3Storage) Upload(ctx context.Context, bucketName string, fileName string, fileData []byte) (string, error) {
	// Add timestamp to filename for uniqueness
	timestamp := time.Now().Unix()
	extension := filepath.Ext(fileName)
	baseName := strings.TrimSuffix(fileName, extension)
	uniqueFileName := fmt.Sprintf("%s_%d%s", baseName, timestamp, extension)

	s.logger.Info("starting image upload",
		slog.String("bucket", bucketName),
		slog.String("original_filename", fileName),
		slog.String("unique_filename", uniqueFileName),
		slog.Int("size", len(fileData)))

	// Determine Content-Type
	contentType := getContentType(extension)

	// Upload file
	info, err := s.client.PutObject(ctx, bucketName, uniqueFileName, bytes.NewReader(fileData), int64(len(fileData)), minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		s.logger.Error("failed to upload file to S3",
			slog.String("bucket", bucketName),
			slog.String("file", uniqueFileName),
			slog.String("error", err.Error()))
		return "", fmt.Errorf("failed to upload file: %w", err)
	}

	// Generate public URL
	publicURL := s.generatePublicURL(bucketName, uniqueFileName)

	s.logger.Info("file uploaded successfully",
		slog.String("bucket", bucketName),
		slog.String("file", uniqueFileName),
		slog.Int64("size", info.Size),
		slog.String("url", publicURL))

	return publicURL, nil
}

// Delete removes a file from storage
func (s *S3Storage) Delete(ctx context.Context, bucketName string, fileName string) error {
	err := s.client.RemoveObject(ctx, bucketName, fileName, minio.RemoveObjectOptions{})
	if err != nil {
		s.logger.Error("failed to delete file from S3",
			slog.String("bucket", bucketName),
			slog.String("file", fileName),
			slog.String("error", err.Error()))
		return fmt.Errorf("failed to delete file: %w", err)
	}

	s.logger.Info("file deleted successfully",
		slog.String("bucket", bucketName),
		slog.String("file", fileName))

	return nil
}

// GetPostImagesBucket returns the bucket name for post images
func (s *S3Storage) GetPostImagesBucket() string {
	return s.config.Buckets.PostImages
}

// GetCommentImagesBucket returns the bucket name for comment images
func (s *S3Storage) GetCommentImagesBucket() string {
	return s.config.Buckets.CommentImages
}

// ensureBucketsExist creates buckets if they don't exist
func (s *S3Storage) ensureBucketsExist(ctx context.Context) error {
	buckets := []string{
		s.config.Buckets.PostImages,
		s.config.Buckets.CommentImages,
	}

	for _, bucketName := range buckets {
		exists, err := s.client.BucketExists(ctx, bucketName)
		if err != nil {
			return fmt.Errorf("failed to check if bucket %s exists: %w", bucketName, err)
		}

		if !exists {
			err = s.client.MakeBucket(ctx, bucketName, minio.MakeBucketOptions{})
			if err != nil {
				return fmt.Errorf("failed to create bucket %s: %w", bucketName, err)
			}

			s.logger.Info("bucket created", slog.String("bucket", bucketName))
		} else {
			s.logger.Debug("bucket already exists", slog.String("bucket", bucketName))
		}
	}

	return nil
}

// generatePublicURL generates public URL for file access
func (s *S3Storage) generatePublicURL(bucketName, fileName string) string {
	scheme := "http"
	if s.config.UseSSL {
		scheme = "https"
	}

	// Replace "minio" with "localhost" for browser access
	publicHost := strings.Replace(s.config.Endpoint, "minio", "localhost", 1)

	return fmt.Sprintf("%s://%s/%s/%s", scheme, publicHost, bucketName, url.PathEscape(fileName))
}

// getContentType determines Content-Type by file extension
func getContentType(extension string) string {
	switch strings.ToLower(extension) {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	case ".bmp":
		return "image/bmp"
	case ".svg":
		return "image/svg+xml"
	default:
		return "application/octet-stream"
	}
}

// Health checks S3 storage availability
func (s *S3Storage) Health(ctx context.Context) error {
	// Check bucket availability
	buckets := []string{
		s.config.Buckets.PostImages,
		s.config.Buckets.CommentImages,
	}

	for _, bucketName := range buckets {
		exists, err := s.client.BucketExists(ctx, bucketName)
		if err != nil {
			return fmt.Errorf("failed to check bucket %s: %w", bucketName, err)
		}
		if !exists {
			return fmt.Errorf("bucket %s does not exist", bucketName)
		}
	}

	return nil
}
