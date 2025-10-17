package main

import (
	"fmt"
)


type Menu struct {
}

func (m *Menu) checkAvailability(pizzaName string) error {
	fmt.Printf("pizza '%s' is available in menu...\n", pizzaName)
	availablePizzas := []string{"Pepperoni", "Margherita", "Hawaiian", "Veggie"}

	for _, pizza := range availablePizzas {
		if pizza == pizzaName {
			fmt.Println("pizza found!")
			return nil
		}
	}
	return fmt.Errorf("sorry, '%s' is not available right now", pizzaName)
}