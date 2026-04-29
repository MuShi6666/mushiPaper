package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"

	"mushiPaper/backend/internal/model"
)

var ErrWallpaperNotFound = errors.New("wallpaper not found")

type WallpaperRepository interface {
	List(query model.WallpaperQuery) ([]model.Wallpaper, int, error)
	GetByID(id string) (model.Wallpaper, error)
	Categories() ([]string, error)
	Create(wallpaper model.Wallpaper) error
}

type MySQLWallpaperRepository struct {
	db *sql.DB
}

func NewMySQLWallpaperRepository(db *sql.DB) *MySQLWallpaperRepository {
	return &MySQLWallpaperRepository{db: db}
}

func (r *MySQLWallpaperRepository) List(query model.WallpaperQuery) ([]model.Wallpaper, int, error) {
	conditions := []string{"1 = 1"}
	args := make([]interface{}, 0, 6)

	if query.Category != "" {
		conditions = append(conditions, "w.category = ?")
		args = append(args, query.Category)
	}

	if query.Keyword != "" {
		conditions = append(conditions, "(w.title LIKE ? OR w.description LIKE ? OR u.username LIKE ?)")
		keyword := "%" + query.Keyword + "%"
		args = append(args, keyword, keyword, keyword)
	}

	whereClause := strings.Join(conditions, " AND ")

	var total int
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM wallpapers w JOIN users u ON u.id = w.uploader_id WHERE %s`, whereClause)
	if err := r.db.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	listArgs := append([]interface{}{}, args...)
	offset := (query.Page - 1) * query.PageSize
	listArgs = append(listArgs, query.PageSize, offset)

	rows, err := r.db.Query(
		fmt.Sprintf(`
			SELECT
				w.id, w.title, COALESCE(w.description, ''), w.category, w.storage_key, w.file_name,
				w.mime_type, w.width, w.height, w.file_size, w.format, w.download_count,
				w.uploader_id, COALESCE(NULLIF(u.display_name, ''), u.username), COALESCE(u.avatar_storage_key, ''), w.created_at, w.updated_at
			FROM wallpapers w
			JOIN users u ON u.id = w.uploader_id
			WHERE %s
			ORDER BY w.created_at DESC
			LIMIT ? OFFSET ?`, whereClause),
		listArgs...,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.Wallpaper, 0)
	for rows.Next() {
		item, err := scanWallpaper(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

func (r *MySQLWallpaperRepository) GetByID(id string) (model.Wallpaper, error) {
	row := r.db.QueryRow(`
		SELECT
			w.id, w.title, COALESCE(w.description, ''), w.category, w.storage_key, w.file_name,
			w.mime_type, w.width, w.height, w.file_size, w.format, w.download_count,
			w.uploader_id, COALESCE(NULLIF(u.display_name, ''), u.username), COALESCE(u.avatar_storage_key, ''), w.created_at, w.updated_at
		FROM wallpapers w
		JOIN users u ON u.id = w.uploader_id
		WHERE w.id = ?`, id)

	item, err := scanWallpaper(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Wallpaper{}, ErrWallpaperNotFound
		}
		return model.Wallpaper{}, err
	}
	return item, nil
}

func (r *MySQLWallpaperRepository) Categories() ([]string, error) {
	rows, err := r.db.Query(`SELECT DISTINCT category FROM wallpapers ORDER BY category ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	values := make([]string, 0)
	for rows.Next() {
		var category string
		if err := rows.Scan(&category); err != nil {
			return nil, err
		}
		values = append(values, category)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	slices.Sort(values)
	return values, nil
}

func (r *MySQLWallpaperRepository) Create(wallpaper model.Wallpaper) error {
	_, err := r.db.Exec(
		`INSERT INTO wallpapers (
			id, title, description, category, storage_key, file_name, mime_type,
			width, height, file_size, format, download_count, uploader_id, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		wallpaper.ID,
		wallpaper.Title,
		wallpaper.Description,
		wallpaper.Category,
		wallpaper.StorageKey,
		wallpaper.FileName,
		wallpaper.MimeType,
		wallpaper.Width,
		wallpaper.Height,
		wallpaper.FileSize,
		wallpaper.Format,
		wallpaper.DownloadCount,
		wallpaper.UploaderID,
		wallpaper.CreatedAt,
		wallpaper.UpdatedAt,
	)
	return err
}

type wallpaperScanner interface {
	Scan(dest ...interface{}) error
}

func scanWallpaper(scanner wallpaperScanner) (model.Wallpaper, error) {
	var item model.Wallpaper
	err := scanner.Scan(
		&item.ID,
		&item.Title,
		&item.Description,
		&item.Category,
		&item.StorageKey,
		&item.FileName,
		&item.MimeType,
		&item.Width,
		&item.Height,
		&item.FileSize,
		&item.Format,
		&item.DownloadCount,
		&item.UploaderID,
		&item.UploaderName,
		&item.UploaderKey,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		return model.Wallpaper{}, err
	}

	item.Tags = []string{}
	return item, nil
}
