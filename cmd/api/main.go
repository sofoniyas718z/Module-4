package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/sofoniyas718z/Module-4/internal/menu"
	"github.com/sofoniyas718z/Module-4/internal/order"
)

type application struct {
	logger *slog.Logger
	dishes menu.DishReader
	orders order.Store
}

// @title Addis Eats API
// @version 1.0
// @description API for managing dishes and food orders.
// @host localhost:8080
// @BasePath /v1
// @schemes http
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

	app := &application{
		logger: logger,
		dishes: menu.NewMemoryStore(),
		orders: order.NewMemoryStore(),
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
