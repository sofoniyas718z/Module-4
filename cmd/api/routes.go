package main

import (
	"net/http"

	_ "github.com/sofoniyas718z/Module-4/docs"
	httpSwagger "github.com/swaggo/http-swagger"
)

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	mux.Handle("GET /swagger/", httpSwagger.Handler())

	mux.HandleFunc("GET /v1/health", app.healthHandler)

	mux.HandleFunc("GET /v1/dishes", app.listMenu)
	mux.HandleFunc("GET /v1/dishes/{id}", app.showDish)

	mux.HandleFunc("POST /v1/auth/login", app.login)
	mux.HandleFunc("POST /v1/auth/refresh", app.refresh)

	mux.Handle("POST /v1/orders", app.requireAuth(http.HandlerFunc(app.createOrder)))
	mux.HandleFunc("GET /v1/orders", app.listOrders)
	mux.HandleFunc("GET /v1/orders/{id}", app.showOrder)
	mux.Handle("PATCH /v1/orders/{id}", app.requireAuth(http.HandlerFunc(app.updateOrderStatus)))

	mux.HandleFunc("/", app.notFoundRoute)

	return app.requestID(secureHeaders(app.logRequest(enableCORS(mux))))
}

func (app *application) notFoundRoute(w http.ResponseWriter, r *http.Request) {
	app.notFound(w, "resource not found")
}
