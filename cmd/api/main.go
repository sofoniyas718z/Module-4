package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/sofoniyas718z/Module-4/internal/menu"
)

type application struct {
	logger *log.Logger
	dishes menu.DishReader
}

func main() {
	addr := os.Getenv("API_ADDR")

	if addr == "" {
		addr = ":8080"
	}

	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)

	app := &application{
		logger: logger,
		dishes: menu.NewMemoryStore(),
	}

	srv := &http.Server{
		Addr:         addr,
		Handler:      app.routes(),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	logger.Printf("starting server on %s", addr)

	err := srv.ListenAndServe()

	if err != nil && err != http.ErrServerClosed {
		logger.Fatal(err)
	}
}
