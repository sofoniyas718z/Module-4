package main

import "net/http"

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", app.healthHandler)
	mux.HandleFunc("GET /menu", app.listMenu)
	mux.HandleFunc("GET /menu/{id}", app.showDish)
	mux.HandleFunc("POST /orders", app.createOrder)

	return mux
}
