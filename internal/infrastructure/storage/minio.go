package storage

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"path/filepath"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/rs/zerolog"
)

// MinIOConfig represents MinIO configuration
type MinIOConfig struct {
	Endpoint        string `yaml:"endpoint"`
	AccessKeyID     string `yaml:"access_key_id"`
	SecretAccessKey string `yaml:"secret_access_key"`
	UseSSL          bool   `yaml:"use_ssl"`
	BucketName      string `yaml:"bucket_name"`
	Region          string `yaml:"region"`
}

// MinIOStorage represents a MinIO object storage client
type MinIOStorage struct {
	client     *minio.Client
	bucketName string
	log        zerolog.Logger
}

// NewMinIOStorage creates a new MinIO storage client
func NewMinIOStorage(cfg MinIOConfig, log zerolog.Logger) (*MinIOStorage, error) {
	log.Info().
		Str("endpoint", cfg.Endpoint).
		Str("bucket", cfg.BucketName).
		Msg("Initializing MinIO client")

	client, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKeyID, cfg.SecretAccessKey, ""),
		Secure: cfg.UseSSL,
		Region: cfg.Region,
	})
	if err != nil {
		log.Error().Err(err).Msg("Failed to create MinIO client")
		return nil, fmt.Errorf("failed to create MinIO client: %w", err)
	}

	storage := &MinIOStorage{
		client:     client,
		bucketName: cfg.BucketName,
		log:        log.With().Str("component", "minio_storage").Logger(),
	}

	// Ensure bucket exists
	ctx := context.Background()
	if err := storage.EnsureBucket(ctx); err != nil {
		return nil, err
	}

	return storage, nil
}

// EnsureBucket ensures the bucket exists, creating it if necessary
func (s *MinIOStorage) EnsureBucket(ctx context.Context) error {
	exists, err := s.client.BucketExists(ctx, s.bucketName)
	if err != nil {
		s.log.Error().Err(err).Msg("Failed to check bucket existence")
		return fmt.Errorf("failed to check bucket existence: %w", err)
	}

	if !exists {
		if err := s.client.MakeBucket(ctx, s.bucketName, minio.MakeBucketOptions{}); err != nil {
			s.log.Error().Err(err).Str("bucket", s.bucketName).Msg("Failed to create bucket")
			return fmt.Errorf("failed to create bucket: %w", err)
		}
		s.log.Info().Str("bucket", s.bucketName).Msg("Bucket created")

		// Set bucket policy for public read
		policy := `{
			"Version": "2012-10-17",
			"Statement": [
				{
					"Effect": "Allow",
					"Principal": {"AWS": ["*"]},
					"Action": ["s3:GetObject"],
					"Resource": ["arn:aws:s3:::` + s.bucketName + `/*"]
				}
			]
		}`
		if err := s.client.SetBucketPolicy(ctx, s.bucketName, policy); err != nil {
			s.log.Warn().Err(err).Msg("Failed to set bucket policy")
		}
	}

	return nil
}

// Upload uploads a file to MinIO
func (s *MinIOStorage) Upload(ctx context.Context, objectName string, reader io.Reader, contentType string, size int64) (string, error) {
	s.log.Info().
		Str("object_name", objectName).
		Str("content_type", contentType).
		Int64("size", size).
		Msg("Uploading file")

	// Set content type based on file extension if not provided
	if contentType == "" {
		contentType = getContentType(objectName)
	}

	info, err := s.client.PutObject(ctx, s.bucketName, objectName, reader, size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		s.log.Error().Err(err).Str("object_name", objectName).Msg("Failed to upload file")
		return "", fmt.Errorf("failed to upload file: %w", err)
	}

	s.log.Info().
		Str("object_name", objectName).
		Str("version_id", info.VersionID).
		Int64("size", info.Size).
		Msg("File uploaded successfully")

	// Generate URL
	u := fmt.Sprintf("/%s/%s", s.bucketName, objectName)
	return u, nil
}

// UploadFromBytes uploads bytes to MinIO
func (s *MinIOStorage) UploadFromBytes(ctx context.Context, objectName string, data []byte, contentType string) (string, error) {
	reader := NewBytesReader(data)
	return s.Upload(ctx, objectName, reader, contentType, int64(len(data)))
}

// Download downloads a file from MinIO
func (s *MinIOStorage) Download(ctx context.Context, objectName string) (io.ReadCloser, error) {
	s.log.Debug().Str("object_name", objectName).Msg("Downloading file")

	object, err := s.client.GetObject(ctx, s.bucketName, objectName, minio.GetObjectOptions{})
	if err != nil {
		s.log.Error().Err(err).Str("object_name", objectName).Msg("Failed to download file")
		return nil, fmt.Errorf("failed to download file: %w", err)
	}

	return object, nil
}

// Delete deletes a file from MinIO
func (s *MinIOStorage) Delete(ctx context.Context, objectName string) error {
	s.log.Info().Str("object_name", objectName).Msg("Deleting file")

	if err := s.client.RemoveObject(ctx, s.bucketName, objectName, minio.RemoveObjectOptions{}); err != nil {
		s.log.Error().Err(err).Str("object_name", objectName).Msg("Failed to delete file")
		return fmt.Errorf("failed to delete file: %w", err)
	}

	s.log.Info().Str("object_name", objectName).Msg("File deleted successfully")
	return nil
}

// GetURL returns the public URL for an object
func (s *MinIOStorage) GetURL(objectName string) string {
	u := url.URL{
		Path: fmt.Sprintf("%s/%s", s.bucketName, objectName),
	}
	return u.String()
}

// GetPresignedURL returns a presigned URL for temporary access
func (s *MinIOStorage) GetPresignedURL(ctx context.Context, objectName string, expiry time.Duration) (string, error) {
	presignedURL, err := s.client.PresignedGetObject(ctx, s.bucketName, objectName, expiry, nil)
	if err != nil {
		s.log.Error().Err(err).Str("object_name", objectName).Msg("Failed to generate presigned URL")
		return "", fmt.Errorf("failed to generate presigned URL: %w", err)
	}

	return presignedURL.String(), nil
}

// ListFiles lists files with a prefix
func (s *MinIOStorage) ListFiles(ctx context.Context, prefix string) ([]string, error) {
	s.log.Debug().Str("prefix", prefix).Msg("Listing files")

	objectCh := s.client.ListObjects(ctx, s.bucketName, minio.ListObjectsOptions{
		Prefix:    prefix,
		Recursive: true,
	})

	var files []string
	for object := range objectCh {
		if object.Err != nil {
			s.log.Error().Err(object.Err).Msg("Error listing objects")
			continue
		}
		files = append(files, object.Key)
	}

	return files, nil
}

// getContentType returns the content type based on file extension
func getContentType(filename string) string {
	ext := filepath.Ext(filename)
	switch ext {
	case ".pdf":
		return "application/pdf"
	case ".doc", ".docx":
		return "application/msword"
	case ".xls", ".xlsx":
		return "application/vnd.ms-excel"
	case ".ppt", ".pptx":
		return "application/vnd.ms-powerpoint"
	case ".txt":
		return "text/plain"
	case ".md":
		return "text/markdown"
	case ".html", ".htm":
		return "text/html"
	case ".json":
		return "application/json"
	case ".xml":
		return "application/xml"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".gif":
		return "image/gif"
	case ".svg":
		return "image/svg+xml"
	case ".mp4":
		return "video/mp4"
	case ".mp3":
		return "audio/mpeg"
	case ".zip":
		return "application/zip"
	default:
		return "application/octet-stream"
	}
}

// BytesReader is a helper for creating readers from byte slices
type BytesReader struct {
	data []byte
	pos  int
}

// Read implements the io.Reader interface
func (b *BytesReader) Read(p []byte) (n int, err error) {
	if b.pos >= len(b.data) {
		return 0, io.EOF
	}
	n = copy(p, b.data[b.pos:])
	b.pos += n
	return n, nil
}

// NewBytesReader creates a new BytesReader from a byte slice
func NewBytesReader(data []byte) *BytesReader {
	return &BytesReader{data: data}
}