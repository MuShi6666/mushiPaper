package router

import (
	"github.com/gin-gonic/gin"

	"mushiPaper/backend/internal/config"
	"mushiPaper/backend/internal/handler"
	"mushiPaper/backend/internal/middleware"
	"mushiPaper/backend/internal/service"
)

func New(cfg config.Config, authService *service.AuthService, wallpaperService *service.WallpaperService) *gin.Engine {
	engine := gin.Default()
	engine.Use(middleware.CORSMiddleware(cfg.App.AllowedOrigins))

	authHandler := handler.NewAuthHandler(authService)
	wallpaperHandler := handler.NewWallpaperHandler(wallpaperService, authService)
	api := engine.Group("/api/v1")
	{
		api.GET("/health", wallpaperHandler.Health)
		api.GET("/wallpapers", wallpaperHandler.List)
		api.GET("/wallpapers/:id", wallpaperHandler.Detail)
		api.GET("/wallpapers/:id/file", wallpaperHandler.StreamImage)
		api.GET("/categories", wallpaperHandler.Categories)
		api.GET("/community/wallpapers", wallpaperHandler.List)

		api.POST("/auth/register", authHandler.Register)
		api.POST("/auth/login", authHandler.Login)
		api.GET("/auth/me", middleware.AuthRequired(authService), authHandler.Me)
		api.POST("/auth/profile", middleware.AuthRequired(authService), authHandler.UpdateProfile)
		api.GET("/users/:id/avatar", authHandler.Avatar)
		api.POST("/wallpapers/upload", middleware.AuthRequired(authService), wallpaperHandler.Upload)
	}

	return engine
}
