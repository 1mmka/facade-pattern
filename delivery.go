package main

import (
	"fmt"
)


type Delivery struct {
}

func (d *Delivery) deliverOrder(address string) {
	fmt.Printf("delivery to %s...\n", address)
	fmt.Println("pizza delivered!")
}