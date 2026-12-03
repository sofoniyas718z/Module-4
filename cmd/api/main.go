package main

import (
	"errors"
	"fmt"

	"github.com/sofoniyas718z/Module-4/internal/delivery"
	"github.com/sofoniyas718z/Module-4/internal/menu"
	"github.com/sofoniyas718z/Module-4/internal/order"
)

func main() {
	dishes := menu.Menu()

	validOrder := order.Order{
		Area: "Bole",
	}

	validOrder.AddItem(dishes[0])
	validOrder.AddItem(dishes[1])

	total, err := validOrder.TotalSantim()

	if err != nil {
		fmt.Println("Valid order error:", err)
	} else {
		fmt.Printf("Valid order total: %d santim\n", total)
	}

	emptyOrder := order.Order{
		Area: "Bole",
	}

	_, err = emptyOrder.TotalSantim()

	if errors.Is(err, order.ErrEmptyOrder) {
		fmt.Println("Empty order detected")
	}

	unservedOrder := order.Order{
		Items: []menu.Dish{dishes[0]},
		Area:  "Ayat",
	}

	_, err = unservedOrder.TotalSantim()

	if errors.Is(err, delivery.ErrUnservedArea) {
		fmt.Println("Unserved delivery area detected")
	}
}
