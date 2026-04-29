package model

import "time"

type User struct {
	ID               string    `json:"id"`
	Username         string    `json:"username"`
	DisplayName      string    `json:"display_name"`
	Email            string    `json:"email"`
	AvatarURL        string    `json:"avatar_url"`
	AvatarStorageKey string    `json:"-"`
	AvatarMimeType   string    `json:"-"`
	PasswordHash     string    `json:"-"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}
