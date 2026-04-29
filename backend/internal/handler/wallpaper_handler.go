package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"mushiPaper/backend/internal/middleware"
	"mushiPaper/backend/internal/model"
	"mushiPaper/backend/internal/repository"
	"mushiPaper/backend/internal/service"
)

type WallpaperHandler struct {
	service     *service.WallpaperService
	authService *service.AuthService
}

func NewWallpaperHandler(service *service.WallpaperService, authService *service.AuthService) *WallpaperHandler {
	return &WallpaperHandler{
		service:     service,
		authService: authService,
	}
}

func (h *WallpaperHandler) Health(c *gin.Context) {
	OK(c, gin.H{"status": "alive"})
}

func (h *WallpaperHandler) List(c *gin.Context) {
	page := parsePositiveInt(c.DefaultQuery("page", "1"), 1)
	pageSize := parsePositiveInt(c.DefaultQuery("page_size", "12"), 12)

	result, err := h.service.List(model.WallpaperQuery{
		Keyword:  c.Query("keyword"),
		Category: c.Query("category"),
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		Error(c, http.StatusInternalServerError, "failed to fetch wallpapers")
		return
	}

	OK(c, result)
}

func (h *WallpaperHandler) Detail(c *gin.Context) {
	item, err := h.service.GetByID(c.Param("id"))
	if err != nil {
		if err == repository.ErrWallpaperNotFound {
			Error(c, http.StatusNotFound, "wallpaper not found")
			return
		}
		Error(c, http.StatusInternalServerError, "failed to fetch wallpaper")
		return
	}

	OK(c, item)
}

func (h *WallpaperHandler) Categories(c *gin.Context) {
	items, err := h.service.Categories()
	if err != nil {
		Error(c, http.StatusInternalServerError, "failed to fetch categories")
		return
	}
	OK(c, gin.H{"items": items})
}

func (h *WallpaperHandler) Upload(c *gin.Context) {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		Error(c, http.StatusBadRequest, "image file is required")
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		Error(c, http.StatusBadRequest, "failed to open uploaded file")
		return
	}
	defer file.Close()

	userID := c.GetString(middleware.CurrentUserIDKey)
	user, err := h.authService.GetByID(userID)
	if err != nil {
		Error(c, http.StatusUnauthorized, "user not found")
		return
	}

	item, err := h.service.Upload(c.Request.Context(), service.UploadWallpaperInput{
		Title:       c.PostForm("title"),
		Description: c.PostForm("description"),
		Category:    c.PostForm("category"),
		FileName:    fileHeader.Filename,
		File:        file,
		Uploader:    user,
	})
	if err != nil {
		Error(c, http.StatusBadRequest, err.Error())
		return
	}

	OK(c, item)
}

func (h *WallpaperHandler) StreamImage(c *gin.Context) {
	reader, size, contentType, err := h.service.OpenWallpaperImage(c.Request.Context(), c.Param("id"))
	if err != nil {
		if errors.Is(err, repository.ErrWallpaperNotFound) {
			Error(c, http.StatusNotFound, "wallpaper not found")
			return
		}
		Error(c, http.StatusInternalServerError, "failed to load wallpaper image")
		return
	}
	defer reader.Close()

	c.DataFromReader(http.StatusOK, size, contentType, reader, nil)
}

func parsePositiveInt(raw string, fallback int) int {
	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}
