package service

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/google/uuid"

	"mushiPaper/backend/internal/model"
	"mushiPaper/backend/internal/repository"
)

type WallpaperService struct {
	repo          repository.WallpaperRepository
	minio         *MinIOService
	publicBaseURL string
}

type WallpaperListResult struct {
	Items    []model.Wallpaper `json:"items"`
	Page     int               `json:"page"`
	PageSize int               `json:"page_size"`
	Total    int               `json:"total"`
}

type UploadWallpaperInput struct {
	Title       string
	Description string
	Category    string
	FileName    string
	File        io.Reader
	Uploader    model.User
}

func NewWallpaperService(repo repository.WallpaperRepository, minio *MinIOService, publicBaseURL string) *WallpaperService {
	return &WallpaperService{
		repo:          repo,
		minio:         minio,
		publicBaseURL: strings.TrimRight(publicBaseURL, "/"),
	}
}

func (s *WallpaperService) List(query model.WallpaperQuery) (WallpaperListResult, error) {
	items, total, err := s.repo.List(query)
	if err != nil {
		return WallpaperListResult{}, err
	}

	for index := range items {
		items[index] = s.decorate(items[index])
	}

	return WallpaperListResult{
		Items:    items,
		Page:     query.Page,
		PageSize: query.PageSize,
		Total:    total,
	}, nil
}

func (s *WallpaperService) GetByID(id string) (model.Wallpaper, error) {
	item, err := s.repo.GetByID(id)
	if err != nil {
		return model.Wallpaper{}, err
	}
	return s.decorate(item), nil
}

func (s *WallpaperService) Categories() ([]string, error) {
	return s.repo.Categories()
}

func (s *WallpaperService) Upload(ctx context.Context, input UploadWallpaperInput) (model.Wallpaper, error) {
	if strings.TrimSpace(input.Title) == "" {
		return model.Wallpaper{}, fmt.Errorf("title is required")
	}
	if strings.TrimSpace(input.Category) == "" {
		return model.Wallpaper{}, fmt.Errorf("category is required")
	}
	if input.File == nil {
		return model.Wallpaper{}, fmt.Errorf("image file is required")
	}

	object, err := s.minio.UploadWallpaper(ctx, input.File, input.FileName, input.Category)
	if err != nil {
		return model.Wallpaper{}, err
	}

	now := time.Now()
	item := model.Wallpaper{
		ID:            uuid.NewString(),
		Title:         strings.TrimSpace(input.Title),
		Description:   strings.TrimSpace(input.Description),
		Category:      strings.TrimSpace(input.Category),
		Tags:          []string{},
		Width:         object.Width,
		Height:        object.Height,
		FileSize:      object.FileSize,
		Format:        object.Format,
		StorageKey:    object.StorageKey,
		DownloadCount: 0,
		UploaderID:    input.Uploader.ID,
		UploaderName:  input.Uploader.DisplayName,
		MimeType:      object.ContentType,
		FileName:      object.FileName,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := s.repo.Create(item); err != nil {
		return model.Wallpaper{}, err
	}

	return s.decorate(item), nil
}

func (s *WallpaperService) OpenWallpaperImage(ctx context.Context, id string) (io.ReadCloser, int64, string, error) {
	item, err := s.repo.GetByID(id)
	if err != nil {
		return nil, 0, "", err
	}

	object, info, err := s.minio.OpenObject(ctx, item.StorageKey)
	if err != nil {
		return nil, 0, "", err
	}

	contentType := info.ContentType
	if contentType == "" {
		contentType = item.MimeType
	}

	return object, info.Size, contentType, nil
}

func (s *WallpaperService) decorate(item model.Wallpaper) model.Wallpaper {
	item.ImageURL = fmt.Sprintf("%s/api/v1/wallpapers/%s/file", s.publicBaseURL, item.ID)
	item.ThumbnailURL = item.ImageURL
	if item.UploaderKey != "" {
		item.UploaderAvatar = fmt.Sprintf("%s/api/v1/users/%s/avatar", s.publicBaseURL, item.UploaderID)
	}
	if item.Tags == nil {
		item.Tags = []string{}
	}
	return item
}
