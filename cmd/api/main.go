package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/sofoniyas718z/Module-4/internal/auth"
	"github.com/sofoniyas718z/Module-4/internal/menu"
	"github.com/sofoniyas718z/Module-4/internal/notify"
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
	notifier       notify.Notifier
	outbox         notify.OutboxStore
	wg             sync.WaitGroup
	notificationMu sync.Mutex
	outboxMu       sync.Mutex
	notifications  map[string]struct{}
	metrics        notificationMetrics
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
	godotenv.Load()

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
		notifier:       notify.LogNotifier{},
		outbox:         notify.NewMemoryOutbox(),
		notifications:  make(map[string]struct{}),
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

	shutdownCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	app.background(func() {
		app.runOutboxWorker(shutdownCtx, 5*time.Second)
	})

	logger.Info("starting server", "address", addr)

	go func() {
		<-shutdownCtx.Done()

		logger.Info("shutting down server")

		ctx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		if err := srv.Shutdown(ctx); err != nil {
			logger.Error("server shutdown failed", "error", err)

			if err := srv.Close(); err != nil {
				logger.Error("server close failed", "error", err)
			}
		}

		app.wg.Wait()

		logger.Info("background tasks completed")
	}()

	err := srv.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		logger.Error("server failed", "error", err)
		os.Exit(1)
	}
}
