package menu

import "errors"

var ErrNotFound = errors.New("dish not found")

type Dish struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	PriceSantim int    `json:"price_santim"`
	IsFasting   bool   `json:"is_fasting"`
}

type DishReader interface {
	All() []Dish
	ByID(id string) (Dish, error)
}

func Menu() []Dish {
	return []Dish{
		{ID: "d1", Name: "Doro Wat", PriceSantim: 45000, IsFasting: false},
		{ID: "d2", Name: "Shiro", PriceSantim: 18000, IsFasting: true},
		{ID: "d3", Name: "Tibs", PriceSantim: 38000, IsFasting: false},
		{ID: "d4", Name: "Misir Wat", PriceSantim: 16000, IsFasting: true},
		{ID: "d5", Name: "Kitfo", PriceSantim: 42000, IsFasting: false},
		{ID: "d6", Name: "Beyaynet", PriceSantim: 25000, IsFasting: true},
		{ID: "d7", Name: "Firfir", PriceSantim: 20000, IsFasting: true},
		{ID: "d8", Name: "Chechebsa", PriceSantim: 15000, IsFasting: true},
	}
}
