package repository

import (
	"database/sql"
	"errors"

	"mushiPaper/backend/internal/model"
)

var ErrUserNotFound = errors.New("user not found")

type UserRepository interface {
	Create(user model.User) error
	GetByID(id string) (model.User, error)
	GetByEmail(email string) (model.User, error)
	GetByUsername(username string) (model.User, error)
	GetByLogin(login string) (model.User, error)
	UpdateProfile(user model.User) error
}

type MySQLUserRepository struct {
	db *sql.DB
}

func NewMySQLUserRepository(db *sql.DB) *MySQLUserRepository {
	return &MySQLUserRepository{db: db}
}

func (r *MySQLUserRepository) Create(user model.User) error {
	_, err := r.db.Exec(
		`INSERT INTO users (id, username, display_name, email, avatar_storage_key, avatar_mime_type, password_hash, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		user.ID,
		user.Username,
		user.DisplayName,
		user.Email,
		user.AvatarStorageKey,
		user.AvatarMimeType,
		user.PasswordHash,
		user.CreatedAt,
		user.UpdatedAt,
	)
	return err
}

func (r *MySQLUserRepository) GetByID(id string) (model.User, error) {
	return r.queryOne(`SELECT id, username, display_name, email, avatar_storage_key, avatar_mime_type, password_hash, created_at, updated_at FROM users WHERE id = ?`, id)
}

func (r *MySQLUserRepository) GetByEmail(email string) (model.User, error) {
	return r.queryOne(`SELECT id, username, display_name, email, avatar_storage_key, avatar_mime_type, password_hash, created_at, updated_at FROM users WHERE email = ?`, email)
}

func (r *MySQLUserRepository) GetByUsername(username string) (model.User, error) {
	return r.queryOne(`SELECT id, username, display_name, email, avatar_storage_key, avatar_mime_type, password_hash, created_at, updated_at FROM users WHERE username = ?`, username)
}

func (r *MySQLUserRepository) GetByLogin(login string) (model.User, error) {
	return r.queryOne(
		`SELECT id, username, display_name, email, avatar_storage_key, avatar_mime_type, password_hash, created_at, updated_at
		 FROM users
		 WHERE email = ? OR username = ?`,
		login,
		login,
	)
}

func (r *MySQLUserRepository) UpdateProfile(user model.User) error {
	_, err := r.db.Exec(
		`UPDATE users
		 SET display_name = ?, avatar_storage_key = ?, avatar_mime_type = ?, updated_at = ?
		 WHERE id = ?`,
		user.DisplayName,
		user.AvatarStorageKey,
		user.AvatarMimeType,
		user.UpdatedAt,
		user.ID,
	)
	return err
}

func (r *MySQLUserRepository) queryOne(query string, args ...interface{}) (model.User, error) {
	var user model.User
	err := r.db.QueryRow(query, args...).Scan(
		&user.ID,
		&user.Username,
		&user.DisplayName,
		&user.Email,
		&user.AvatarStorageKey,
		&user.AvatarMimeType,
		&user.PasswordHash,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.User{}, ErrUserNotFound
		}
		return model.User{}, err
	}
	return user, nil
}
