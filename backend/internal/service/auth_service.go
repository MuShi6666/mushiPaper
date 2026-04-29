package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"mushiPaper/backend/internal/config"
	"mushiPaper/backend/internal/model"
	"mushiPaper/backend/internal/repository"
)

var ErrInvalidCredentials = errors.New("invalid credentials")

type AuthService struct {
	config        config.AuthConfig
	users         repository.UserRepository
	minio         *MinIOService
	publicBaseURL string
}

type RegisterInput struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginInput struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

type AuthResult struct {
	Token string     `json:"token"`
	User  model.User `json:"user"`
}

type UpdateProfileInput struct {
	DisplayName string
	AvatarFile  io.Reader
	AvatarName  string
}

type UserClaims struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

func NewAuthService(cfg config.AuthConfig, users repository.UserRepository, minio *MinIOService, publicBaseURL string) *AuthService {
	return &AuthService{
		config:        cfg,
		users:         users,
		minio:         minio,
		publicBaseURL: strings.TrimRight(publicBaseURL, "/"),
	}
}

func (s *AuthService) Register(input RegisterInput) (AuthResult, error) {
	username := strings.TrimSpace(input.Username)
	email := strings.ToLower(strings.TrimSpace(input.Email))
	password := strings.TrimSpace(input.Password)

	if username == "" || email == "" || password == "" {
		return AuthResult{}, fmt.Errorf("username, email and password are required")
	}

	if _, err := s.users.GetByUsername(username); err == nil {
		return AuthResult{}, fmt.Errorf("username already exists")
	} else if !errors.Is(err, repository.ErrUserNotFound) {
		return AuthResult{}, err
	}

	if _, err := s.users.GetByEmail(email); err == nil {
		return AuthResult{}, fmt.Errorf("email already exists")
	} else if !errors.Is(err, repository.ErrUserNotFound) {
		return AuthResult{}, err
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return AuthResult{}, err
	}

	now := time.Now()
	user := model.User{
		ID:           uuid.NewString(),
		Username:     username,
		DisplayName:  username,
		Email:        email,
		PasswordHash: string(passwordHash),
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.users.Create(user); err != nil {
		return AuthResult{}, err
	}

	token, err := s.issueToken(user)
	if err != nil {
		return AuthResult{}, err
	}

	return AuthResult{
		Token: token,
		User:  s.decorateUser(user),
	}, nil
}

func (s *AuthService) Login(input LoginInput) (AuthResult, error) {
	login := strings.TrimSpace(input.Login)
	if login == "" || strings.TrimSpace(input.Password) == "" {
		return AuthResult{}, fmt.Errorf("login and password are required")
	}

	user, err := s.users.GetByLogin(login)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return AuthResult{}, ErrInvalidCredentials
		}
		return AuthResult{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)); err != nil {
		return AuthResult{}, ErrInvalidCredentials
	}

	token, err := s.issueToken(user)
	if err != nil {
		return AuthResult{}, err
	}

	return AuthResult{
		Token: token,
		User:  s.decorateUser(user),
	}, nil
}

func (s *AuthService) GetByID(id string) (model.User, error) {
	user, err := s.users.GetByID(id)
	if err != nil {
		return model.User{}, err
	}
	return s.decorateUser(user), nil
}

func (s *AuthService) UpdateProfile(ctx context.Context, userID string, input UpdateProfileInput) (model.User, error) {
	user, err := s.users.GetByID(userID)
	if err != nil {
		return model.User{}, err
	}

	displayName := strings.TrimSpace(input.DisplayName)
	if displayName != "" {
		user.DisplayName = displayName
	}
	if user.DisplayName == "" {
		user.DisplayName = user.Username
	}

	if input.AvatarFile != nil {
		object, err := s.minio.UploadAvatar(ctx, input.AvatarFile, input.AvatarName, user.ID)
		if err != nil {
			return model.User{}, err
		}
		user.AvatarStorageKey = object.StorageKey
		user.AvatarMimeType = object.ContentType
	}

	user.UpdatedAt = time.Now()
	if err := s.users.UpdateProfile(user); err != nil {
		return model.User{}, err
	}

	return s.decorateUser(user), nil
}

func (s *AuthService) OpenAvatar(ctx context.Context, userID string) (io.ReadCloser, int64, string, error) {
	user, err := s.users.GetByID(userID)
	if err != nil {
		return nil, 0, "", err
	}
	if user.AvatarStorageKey == "" {
		return nil, 0, "", repository.ErrUserNotFound
	}

	object, info, err := s.minio.OpenObject(ctx, user.AvatarStorageKey)
	if err != nil {
		return nil, 0, "", err
	}

	contentType := info.ContentType
	if contentType == "" {
		contentType = user.AvatarMimeType
	}
	return object, info.Size, contentType, nil
}

func (s *AuthService) ParseToken(token string) (UserClaims, error) {
	claims := UserClaims{}
	parsedToken, err := jwt.ParseWithClaims(token, &claims, func(_ *jwt.Token) (interface{}, error) {
		return []byte(s.config.JWTSecret), nil
	})
	if err != nil {
		return UserClaims{}, err
	}
	if !parsedToken.Valid {
		return UserClaims{}, fmt.Errorf("invalid token")
	}
	return claims, nil
}

func (s *AuthService) issueToken(user model.User) (string, error) {
	expiresAt := time.Now().Add(time.Duration(s.config.TokenTTLHours) * time.Hour)
	claims := UserClaims{
		UserID:   user.ID,
		Username: user.Username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   user.ID,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.config.JWTSecret))
}

func (s *AuthService) decorateUser(user model.User) model.User {
	if user.DisplayName == "" {
		user.DisplayName = user.Username
	}
	if user.AvatarStorageKey != "" {
		user.AvatarURL = fmt.Sprintf("%s/api/v1/users/%s/avatar", s.publicBaseURL, user.ID)
	}
	return user
}
