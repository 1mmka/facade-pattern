package main

import (
	"fmt"
	// "log"
)


type Payment struct {
}

func (p *Payment) processPayment(amount int) error {
	fmt.Printf("processing payment %d amount...\n", amount)
	if amount < 500 {
		return fmt.Errorf("minimum amount should be 500")
	}
	fmt.Println("payment successful!")
	return nil
}