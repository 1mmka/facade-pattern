package main

import (
	"fmt"
)


type Kitchen struct{
}

func (k *Kitchen) preparePizza(pizzaName string) {
	fmt.Printf("preparing pizza '%s'...\n", pizzaName)
	fmt.Println("pizza is ready!")
}