CREATE TABLE IF NOT EXISTS users (
  id VARCHAR(36) PRIMARY KEY,
  username VARCHAR(50) NOT NULL UNIQUE,
  email VARCHAR(120) NOT NULL UNIQUE,
  password_hash VARCHAR(255) NOT NULL,
  created_at DATETIME NOT NULL,
  updated_at DATETIME NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS wallpapers (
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
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
