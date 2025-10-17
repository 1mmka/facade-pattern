package main

import (
	"fmt"
)

type Notification struct {
}

func (n *Notification) sendDeliveryNotification(pizzaName string) {
	fmt.Printf("sending notification: 'your %s pizza delivered!'\n", pizzaName)
}