package store

import (
	"bytes"
	"context"
	"fmt"
	"io"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// AudioObjectStore abstracts S3-compatible audio blob storage.
type AudioObjectStore interface {
	EnsureBucket(ctx context.Context) error
	PutAudio(ctx context.Context, objectKey string, data []byte, contentType string) error
	GetAudio(ctx context.Context, objectKey string) (io.ReadCloser, string, int64, error)
}

// S3Store implements AudioObjectStore using minio-go (compatible with MinIO, AWS S3, and GCS).
type S3Store struct {
	client *minio.Client
	bucket string
	region string
}

// NewS3Store constructs an S3-compatible object storage client.
func NewS3Store(endpoint, accessKey, secretKey, bucket, region string, useSSL bool) (*S3Store, error) {
	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
		Region: region,
	})
	if err != nil {
		return nil, fmt.Errorf("create minio client: %w", err)
	}
	return &S3Store{
		client: client,
		bucket: bucket,
		region: region,
	}, nil
}

// EnsureBucket creates the configured bucket if it does not already exist.
func (s *S3Store) EnsureBucket(ctx context.Context) error {
	exists, err := s.client.BucketExists(ctx, s.bucket)
	if err != nil {
		return fmt.Errorf("check bucket %q: %w", s.bucket, err)
	}
	if !exists {
		if err := s.client.MakeBucket(ctx, s.bucket, minio.MakeBucketOptions{Region: s.region}); err != nil {
			return fmt.Errorf("create bucket %q: %w", s.bucket, err)
		}
	}
	return nil
}

// PutAudio uploads an audio byte slice to S3 under objectKey.
func (s *S3Store) PutAudio(ctx context.Context, objectKey string, data []byte, contentType string) error {
	if contentType == "" {
		contentType = "audio/wav"
	}
	reader := bytes.NewReader(data)
	_, err := s.client.PutObject(ctx, s.bucket, objectKey, reader, int64(len(data)), minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return fmt.Errorf("put audio %q: %w", objectKey, err)
	}
	return nil
}

// GetAudio opens a streaming reader for an audio object stored in S3.
func (s *S3Store) GetAudio(ctx context.Context, objectKey string) (io.ReadCloser, string, int64, error) {
	obj, err := s.client.GetObject(ctx, s.bucket, objectKey, minio.GetObjectOptions{})
	if err != nil {
		return nil, "", 0, fmt.Errorf("get audio %q: %w", objectKey, err)
	}
	info, err := obj.Stat()
	if err != nil {
		_ = obj.Close()
		return nil, "", 0, fmt.Errorf("stat audio %q: %w", objectKey, err)
	}
	contentType := info.ContentType
	if contentType == "" {
		contentType = "audio/wav"
	}
	return obj, contentType, info.Size, nil
}
