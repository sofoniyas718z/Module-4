package main

import (
	"net/http"

	_ "github.com/sofoniyas718z/Module-4/docs"
	"github.com/sofoniyas718z/Module-4/internal/user"
	httpSwagger "github.com/swaggo/http-swagger"
)

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	mux.Handle("GET /swagger/", httpSwagger.Handler())
	mux.HandleFunc("GET /debug/metrics", app.metricsHandler)

	mux.HandleFunc("GET /v1/health", app.healthHandler)

	mux.HandleFunc("GET /v1/dishes", app.listMenu)
	mux.HandleFunc("GET /v1/dishes/{id}", app.showDish)

	mux.Handle("POST /v1/auth/login", app.loginRateLimit(http.HandlerFunc(app.login)))
	mux.HandleFunc("POST /v1/auth/refresh", app.refresh)

	mux.Handle("POST /v1/orders", app.role(http.HandlerFunc(app.createOrder), user.RoleCustomer))
	mux.Handle("GET /v1/orders", app.authed(http.HandlerFunc(app.listOrders)))
	mux.Handle("GET /v1/orders/{id}", app.authed(http.HandlerFunc(app.showOrder)))
	mux.Handle("PATCH /v1/orders/{id}", app.role(
		http.HandlerFunc(app.updateOrderStatus),
		user.RoleCustomer,
		user.RoleCourier,
		user.RoleRestaurant,
	))
	mux.Handle("POST /v1/dishes/{id}/image", app.role(
		http.HandlerFunc(app.uploadDishImage),
		user.RoleRestaurant,
	))
	mux.HandleFunc("GET /v1/dishes/{id}/image", app.showDishImage)

	mux.HandleFunc("/", app.notFoundRoute)

	return app.requestID(secureHeaders(app.logRequest(enableCORS(app.rateLimit(mux)))))
}

func (app *application) notFoundRoute(w http.ResponseWriter, r *http.Request) {
	app.notFound(w, r, "resource not found")
}
