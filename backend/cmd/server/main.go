package main

import (
	"log"

	"github.com/joho/godotenv"

	"mushiPaper/backend/internal/config"
	"mushiPaper/backend/internal/repository"
	"mushiPaper/backend/internal/router"
	"mushiPaper/backend/internal/service"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Print("no .env file found, using system environment variables")
	}

	cfg := config.Load()
	db, err := repository.OpenMySQL(cfg.DB)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := repository.AutoMigrate(db); err != nil {
		log.Fatal(err)
	}

	userRepo := repository.NewMySQLUserRepository(db)
	wallpaperRepo := repository.NewMySQLWallpaperRepository(db)
	minioService, err := service.NewMinIOService(cfg.MinIO)
	if err != nil {
		log.Fatal(err)
	}
	authService := service.NewAuthService(cfg.Auth, userRepo, minioService, cfg.App.PublicBaseURL)
	wallpaperService := service.NewWallpaperService(wallpaperRepo, minioService, cfg.App.PublicBaseURL)
	engine := router.New(cfg, authService, wallpaperService)

	log.Printf("%s listening on :%s", cfg.App.Name, cfg.App.Port)
	if err := engine.Run(":" + cfg.App.Port); err != nil {
		log.Fatal(err)
	}
}
