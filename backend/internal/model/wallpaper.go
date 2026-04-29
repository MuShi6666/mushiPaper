package model

import "time"

type Wallpaper struct {
	ID             string    `json:"id"`
	Title          string    `json:"title"`
	Description    string    `json:"description"`
	ImageURL       string    `json:"image_url"`
	ThumbnailURL   string    `json:"thumbnail_url"`
	Category       string    `json:"category"`
	Tags           []string  `json:"tags"`
	Width          int       `json:"width"`
	Height         int       `json:"height"`
	FileSize       int64     `json:"file_size"`
	Format         string    `json:"format"`
	StorageKey     string    `json:"-"`
	DownloadCount  int       `json:"download_count"`
	UploaderID     string    `json:"-"`
	UploaderName   string    `json:"uploader_name"`
	UploaderAvatar string    `json:"uploader_avatar_url"`
	UploaderKey    string    `json:"-"`
	MimeType       string    `json:"-"`
	FileName       string    `json:"file_name"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type WallpaperQuery struct {
	Keyword  string
	Category string
	Page     int
	PageSize int
}
