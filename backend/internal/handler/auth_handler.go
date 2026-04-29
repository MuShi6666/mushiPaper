package handler

import (
	"errors"
	"mime/multipart"
	"net/http"

	"github.com/gin-gonic/gin"

	"mushiPaper/backend/internal/middleware"
	"mushiPaper/backend/internal/service"
)

type AuthHandler struct {
	service *service.AuthService
}

func NewAuthHandler(service *service.AuthService) *AuthHandler {
	return &AuthHandler{service: service}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var input service.RegisterInput
	if err := c.ShouldBindJSON(&input); err != nil {
		Error(c, http.StatusBadRequest, "invalid request body")
		return
	}

	result, err := h.service.Register(input)
	if err != nil {
		Error(c, http.StatusBadRequest, err.Error())
		return
	}

	OK(c, result)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var input service.LoginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		Error(c, http.StatusBadRequest, "invalid request body")
		return
	}

	result, err := h.service.Login(input)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			Error(c, http.StatusUnauthorized, "invalid username/email or password")
			return
		}
		Error(c, http.StatusBadRequest, err.Error())
		return
	}

	OK(c, result)
}

func (h *AuthHandler) Me(c *gin.Context) {
	userID := c.GetString(middleware.CurrentUserIDKey)
	user, err := h.service.GetByID(userID)
	if err != nil {
		Error(c, http.StatusUnauthorized, "user not found")
		return
	}

	OK(c, user)
}

func (h *AuthHandler) UpdateProfile(c *gin.Context) {
	userID := c.GetString(middleware.CurrentUserIDKey)
	displayName := c.PostForm("display_name")

	var fileReader multipart.File
	var fileHeader *multipart.FileHeader
	var err error
	fileHeader, err = c.FormFile("avatar")
	if err == nil {
		fileReader, err = fileHeader.Open()
		if err != nil {
			Error(c, http.StatusBadRequest, "failed to open avatar file")
			return
		}
		defer fileReader.Close()
	} else if !errors.Is(err, http.ErrMissingFile) {
		Error(c, http.StatusBadRequest, "invalid avatar file")
		return
	}

	user, err := h.service.UpdateProfile(c.Request.Context(), userID, service.UpdateProfileInput{
		DisplayName: displayName,
		AvatarFile:  fileReader,
		AvatarName:  avatarFileName(fileHeader),
	})
	if err != nil {
		Error(c, http.StatusBadRequest, err.Error())
		return
	}

	OK(c, user)
}

func (h *AuthHandler) Avatar(c *gin.Context) {
	reader, size, contentType, err := h.service.OpenAvatar(c.Request.Context(), c.Param("id"))
	if err != nil {
		Error(c, http.StatusNotFound, "avatar not found")
		return
	}
	defer reader.Close()

	c.DataFromReader(http.StatusOK, size, contentType, reader, nil)
}

func avatarFileName(fileHeader *multipart.FileHeader) string {
	if fileHeader == nil {
		return ""
	}
	return fileHeader.Filename
}
