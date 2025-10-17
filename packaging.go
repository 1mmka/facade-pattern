package main

import (
	"fmt"
)


type Packaging struct {
}

func (p *Packaging) packPizza(pizzaName string) {
	fmt.Printf("packaging pizza '%s'...\n", pizzaName)
	fmt.Println("pizza packed successfully!")
}