package main

import "net/http"

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /v1/health", app.healthHandler)

	mux.HandleFunc("GET /v1/dishes", app.listMenu)
	mux.HandleFunc("GET /v1/dishes/{id}", app.showDish)

	mux.HandleFunc("POST /v1/orders", app.createOrder)
	mux.HandleFunc("GET /v1/orders", app.listOrders)
	mux.HandleFunc("GET /v1/orders/{id}", app.showOrder)
	mux.HandleFunc("PATCH /v1/orders/{id}", app.updateOrderStatus)
	mux.HandleFunc("/", app.notFoundRoute)

	return secureHeaders(app.logRequest(enableCORS(mux)))
}

func (app *application) notFoundRoute(w http.ResponseWriter, r *http.Request) {
	app.notFound(w, "resource not found")
}
