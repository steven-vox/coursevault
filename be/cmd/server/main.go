package main

import (
	"context"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/stevenvo/coursevault/be/internal/config"
	"github.com/stevenvo/coursevault/be/internal/domain"
	"github.com/stevenvo/coursevault/be/internal/handler"
	"github.com/stevenvo/coursevault/be/internal/repository"
	"github.com/stevenvo/coursevault/be/internal/router"
	"github.com/stevenvo/coursevault/be/internal/service"
)

func main() {
	cfg := config.Load()

	// Validate required config
	if cfg.JWTSecret == "" {
		log.Fatal("JWT_SECRET environment variable is required")
	}
	if cfg.GoogleClientID == "" {
		log.Fatal("GOOGLE_CLIENT_ID environment variable is required")
	}

	// ---------- Database (GORM) ----------
	db, err := gorm.Open(postgres.Open(cfg.DSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		log.Fatalf("failed to connect to postgres: %v", err)
	}

	// Enable uuid-ossp extension
	db.Exec(`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`)

	// Auto-migrate all domain models
	if err := db.AutoMigrate(
		&domain.User{},
		&domain.GoogleAccount{},
		&domain.Course{},
		&domain.Progress{},
		&domain.Note{},
		&domain.Bookmark{},
	); err != nil {
		log.Fatalf("failed to auto-migrate: %v", err)
	}

	// ---------- Redis ----------
	redisOpts, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		log.Fatalf("invalid redis url: %v", err)
	}
	redisClient := redis.NewClient(redisOpts)
	if err := redisClient.Ping(context.Background()).Err(); err != nil {
		log.Fatalf("failed to connect to redis: %v", err)
	}
	defer redisClient.Close()

	// ---------- Services ----------
	repo := repository.NewPostgres(db)
	cacheSvc := service.NewCache(redisClient, cfg.CacheTTL)
	authSvc := service.NewAuth(cfg.GoogleClientID, cfg.JWTSecret, cfg.JWTExpiry)
	driveSvc := service.NewDrive(cacheSvc)

	// ---------- Handlers ----------
	authHandler := handler.NewAuthHandler(authSvc, repo, cfg)
	courseHandler := handler.NewCourseHandler(driveSvc, repo)
	accountHandler := handler.NewAccountHandler(repo)
	progressHandler := handler.NewProgressHandler(repo)
	noteHandler := handler.NewNoteHandler(repo)
	bookmarkHandler := handler.NewBookmarkHandler(repo)
	streamHandler := handler.NewStreamHandler(repo)

	// ---------- Router ----------
	r := gin.Default()
	router.Setup(r, authSvc, authHandler, courseHandler, accountHandler, progressHandler, noteHandler, bookmarkHandler, streamHandler, cfg.CORSOrigin)

	// ---------- Start ----------
	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("CourseVault API starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
