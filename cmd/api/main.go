package main

import (
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/sofoniyas718z/Module-4/internal/auth"
	"github.com/sofoniyas718z/Module-4/internal/menu"
	"github.com/sofoniyas718z/Module-4/internal/order"
	"github.com/sofoniyas718z/Module-4/internal/storage"
	"github.com/sofoniyas718z/Module-4/internal/user"
)

type application struct {
	logger         *slog.Logger
	dishes         menu.DishReader
	dishImages     menu.DishImageWriter
	orders         order.Store
	users          *user.MemoryStore
	tokens         *auth.TokenManager
	refreshTokens  *auth.RefreshStore
	limiter        *rateLimiter
	files          storage.Store
	maxUploadBytes int64
}

// @title Addis Eats API
// @version 1.0
// @description API for managing dishes and food orders.
// @host localhost:8080
// @BasePath /v1
// @schemes http
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Enter your JWT as: Bearer <token>
func main() {
	addr := os.Getenv("API_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	var handler slog.Handler

	if os.Getenv("APP_ENV") == "production" {
		handler = slog.NewJSONHandler(os.Stdout, nil)
	} else {
		handler = slog.NewTextHandler(os.Stdout, nil)
	}

	logger := slog.New(handler)
	secret := os.Getenv("JWT_SECRET")

	if len(secret) < 32 {
		logger.Error("JWT_SECRET must contain at least 32 characters")
		os.Exit(1)
	}
	uploadDir := os.Getenv("UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = "./uploads"
	}
	maxUploadBytes := int64(5 << 20)

	if value := os.Getenv("MAX_UPLOAD_BYTES"); value != "" {
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err != nil || parsed <= 0 {
			logger.Error("MAX_UPLOAD_BYTES must be a positive integer")
			os.Exit(1)
		}
		maxUploadBytes = parsed
	}

	tokens := auth.NewTokenManager(
		secret,
		"addis-eats",
		"addis-eats-api",
		15*time.Minute,
	)

	dishStore := menu.NewMemoryStore()

	app := &application{
		logger:         logger,
		dishes:         dishStore,
		dishImages:     dishStore,
		orders:         order.NewMemoryStore(),
		users:          user.NewMemoryStore(),
		tokens:         tokens,
		refreshTokens:  auth.NewRefreshStore(),
		limiter:        newRateLimiter(),
		files:          storage.NewLocal(uploadDir),
		maxUploadBytes: maxUploadBytes,
	}

	if err := user.SeedUsers(app.users); err != nil {
		logger.Error("failed to seed users", "error", err)
		os.Exit(1)
	}

	srv := &http.Server{
		Addr:         addr,
		Handler:      app.routes(),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	logger.Info("starting server", "address", addr)

	err := srv.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		logger.Error("server failed", "error", err)
		os.Exit(1)
	}
}
