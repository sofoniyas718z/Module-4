package main

import (
	"github.com/sofoniyas718z/Module-4/internal/menu"
	"github.com/sofoniyas718z/Module-4/internal/order"
)

type PaginationMetadata struct {
	Page  int `json:"page"`
	Limit int `json:"limit"`
	Total int `json:"total"`
	Pages int `json:"pages"`
}

type ListDishesResponse struct {
	Data []menu.Dish        `json:"data"`
	Meta PaginationMetadata `json:"meta"`
}

type ErrorResponse struct {
	Error ErrorDetails `json:"error"`
}

type ErrorDetails struct {
	Message string `json:"message"`
}
type DishResponse struct {
	Data menu.Dish `json:"data"`
}
type HealthResponse struct {
	Data HealthData `json:"data"`
}

type HealthData struct {
	Status string `json:"status"`
}

type OrderResponse struct {
	Data order.Order `json:"data"`
}

type ListOrdersResponse struct {
	Data []*order.Order `json:"data"`
	Meta OrdersMetadata `json:"meta"`
}

type OrdersMetadata struct {
	Count   int          `json:"count"`
	Filters OrderFilters `json:"filters"`
}

type OrderFilters struct {
	Status string `json:"status"`
	Area   string `json:"area"`
}

type UpdateOrderStatusRequest struct {
	Status *order.Status `json:"status"`
}
