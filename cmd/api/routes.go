package main

import "net/http"

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", app.healthHandler)
	mux.HandleFunc("GET /orders", app.listOrders)
	mux.HandleFunc("GET /menu", app.listMenu)
	mux.HandleFunc("GET /menu/{id}", app.showDish)

	mux.HandleFunc("POST /orders", app.createOrder)
	mux.HandleFunc("GET /orders/{id}", app.showOrder)

	mux.HandleFunc("/", app.notFoundRoute)

	return mux
}

func (app *application) notFoundRoute(w http.ResponseWriter, r *http.Request) {
	app.notFound(w, "the requested resource was not found")
}
