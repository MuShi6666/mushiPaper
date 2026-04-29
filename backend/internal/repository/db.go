package repository

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"

	"mushiPaper/backend/internal/config"
)

func OpenMySQL(cfg config.DBConfig) (*sql.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&charset=utf8mb4&loc=Local",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.Name,
	)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("open mysql: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping mysql: %w", err)
	}

	return db, nil
}

func AutoMigrate(db *sql.DB) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id VARCHAR(36) PRIMARY KEY,
			username VARCHAR(50) NOT NULL UNIQUE,
			display_name VARCHAR(80) NOT NULL DEFAULT '',
			email VARCHAR(120) NOT NULL UNIQUE,
			avatar_storage_key VARCHAR(255) NOT NULL DEFAULT '',
			avatar_mime_type VARCHAR(120) NOT NULL DEFAULT '',
			password_hash VARCHAR(255) NOT NULL,
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;`,
		`CREATE TABLE IF NOT EXISTS wallpapers (
			id VARCHAR(36) PRIMARY KEY,
			title VARCHAR(120) NOT NULL,
			description TEXT NULL,
			category VARCHAR(60) NOT NULL,
			storage_key VARCHAR(255) NOT NULL UNIQUE,
			file_name VARCHAR(255) NOT NULL,
			mime_type VARCHAR(120) NOT NULL,
			width INT NOT NULL DEFAULT 0,
			height INT NOT NULL DEFAULT 0,
			file_size BIGINT NOT NULL DEFAULT 0,
			format VARCHAR(20) NOT NULL,
			download_count INT NOT NULL DEFAULT 0,
			uploader_id VARCHAR(36) NOT NULL,
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL,
			INDEX idx_wallpapers_category (category),
			INDEX idx_wallpapers_created_at (created_at),
			INDEX idx_wallpapers_uploader_id (uploader_id),
			CONSTRAINT fk_wallpapers_uploader FOREIGN KEY (uploader_id) REFERENCES users(id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;`,
	}

	for _, statement := range statements {
		if _, err := db.Exec(statement); err != nil {
			return fmt.Errorf("auto migrate: %w", err)
		}
	}

	return nil
}
