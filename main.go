package main

import (
	"log"
)

func main() {
	order := newPizzaOrderFacade()
	err := order.OrderPizza("Margherita", "abu dhabi plaza, office 12.34K", 1000)

	if err != nil {
		log.Fatal("order-failed:", err.Error())
	}
}