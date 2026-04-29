package service

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"io"
	"mime"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"time"

	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"golang.org/x/image/webp"

	"mushiPaper/backend/internal/config"
)

type MinIOService struct {
	client     *minio.Client
	config     config.MinIOConfig
	bucketErr  error
	bucketOnce sync.Once
}

type StoredObject struct {
	StorageKey  string
	FileName    string
	ContentType string
	Format      string
	FileSize    int64
	Width       int
	Height      int
}

func init() {
	image.RegisterFormat("webp", "RIFF????WEBPVP8", webp.Decode, webp.DecodeConfig)
	image.RegisterFormat("webp", "RIFF????WEBPVP8L", webp.Decode, webp.DecodeConfig)
	image.RegisterFormat("webp", "RIFF????WEBPVP8X", webp.Decode, webp.DecodeConfig)
}

func NewMinIOService(cfg config.MinIOConfig) (*MinIOService, error) {
	if cfg.Endpoint == "" || cfg.AccessKey == "" || cfg.SecretKey == "" {
		return &MinIOService{config: cfg}, nil
	}

	client, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.UseSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("init minio: %w", err)
	}

	return &MinIOService{
		client: client,
		config: cfg,
	}, nil
}

func (s *MinIOService) UploadWallpaper(ctx context.Context, file io.Reader, originalName, category string) (StoredObject, error) {
	safeCategory := slugify(category)
	if safeCategory == "" {
		safeCategory = "community"
	}

	return s.uploadImage(ctx, file, originalName, fmt.Sprintf("community/%s/%s", safeCategory, time.Now().Format("2006/01")))
}

func (s *MinIOService) UploadAvatar(ctx context.Context, file io.Reader, originalName, userID string) (StoredObject, error) {
	return s.uploadImage(ctx, file, originalName, fmt.Sprintf("avatars/%s", userID))
}

func (s *MinIOService) uploadImage(ctx context.Context, file io.Reader, originalName, prefix string) (StoredObject, error) {
	if s.client == nil {
		return StoredObject{}, fmt.Errorf("minio is not configured")
	}

	if err := s.ensureBucket(ctx); err != nil {
		return StoredObject{}, err
	}

	data, err := io.ReadAll(file)
	if err != nil {
		return StoredObject{}, fmt.Errorf("read upload file: %w", err)
	}

	if len(data) == 0 {
		return StoredObject{}, fmt.Errorf("uploaded file is empty")
	}

	contentType := http.DetectContentType(data[:min(len(data), 512)])
	if !strings.HasPrefix(contentType, "image/") {
		return StoredObject{}, fmt.Errorf("only image uploads are supported")
	}

	imageConfig, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return StoredObject{}, fmt.Errorf("decode image metadata: %w", err)
	}

	extension := filepath.Ext(originalName)
	if extension == "" {
		extension = extensionForFormat(format)
	}
	if extension == "" {
		extension = extensionFromContentType(contentType)
	}
	if extension == "" {
		extension = ".jpg"
	}

	objectID := uuid.NewString()
	storageKey := fmt.Sprintf("%s/%s%s", strings.Trim(prefix, "/"), objectID, extension)

	_, err = s.client.PutObject(ctx, s.config.Bucket, storageKey, bytes.NewReader(data), int64(len(data)), minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return StoredObject{}, fmt.Errorf("upload object to minio: %w", err)
	}

	return StoredObject{
		StorageKey:  storageKey,
		FileName:    filepath.Base(originalName),
		ContentType: contentType,
		Format:      normalizeFormat(format, extension),
		FileSize:    int64(len(data)),
		Width:       imageConfig.Width,
		Height:      imageConfig.Height,
	}, nil
}

func (s *MinIOService) OpenObject(ctx context.Context, storageKey string) (*minio.Object, minio.ObjectInfo, error) {
	if s.client == nil {
		return nil, minio.ObjectInfo{}, fmt.Errorf("minio is not configured")
	}

	object, err := s.client.GetObject(ctx, s.config.Bucket, storageKey, minio.GetObjectOptions{})
	if err != nil {
		return nil, minio.ObjectInfo{}, err
	}

	info, err := object.Stat()
	if err != nil {
		return nil, minio.ObjectInfo{}, err
	}

	return object, info, nil
}

func (s *MinIOService) ensureBucket(ctx context.Context) error {
	s.bucketOnce.Do(func() {
		exists, err := s.client.BucketExists(ctx, s.config.Bucket)
		if err != nil {
			s.bucketErr = fmt.Errorf("check bucket: %w", err)
			return
		}
		if !exists {
			if err := s.client.MakeBucket(ctx, s.config.Bucket, minio.MakeBucketOptions{}); err != nil {
				s.bucketErr = fmt.Errorf("create bucket: %w", err)
				return
			}
		}
	})
	return s.bucketErr
}

func extensionForFormat(format string) string {
	switch strings.ToLower(format) {
	case "jpeg":
		return ".jpg"
	case "png":
		return ".png"
	case "gif":
		return ".gif"
	case "webp":
		return ".webp"
	default:
		return ""
	}
}

func extensionFromContentType(contentType string) string {
	extensions, _ := mime.ExtensionsByType(contentType)
	if len(extensions) == 0 {
		return ""
	}
	return extensions[0]
}

func normalizeFormat(format, extension string) string {
	if format != "" {
		return strings.ToLower(format)
	}
	return strings.TrimPrefix(strings.ToLower(extension), ".")
}

func slugify(value string) string {
	lowered := strings.ToLower(strings.TrimSpace(value))
	var builder strings.Builder
	lastDash := false
	for _, char := range lowered {
		switch {
		case char >= 'a' && char <= 'z', char >= '0' && char <= '9':
			builder.WriteRune(char)
			lastDash = false
		case !lastDash:
			builder.WriteByte('-')
			lastDash = true
		}
	}
	return strings.Trim(builder.String(), "-")
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
