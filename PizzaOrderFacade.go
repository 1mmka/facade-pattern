package main

import (
	"fmt"
)

type PizzaOrderFacade struct {
	menu         *Menu
	payment      *Payment
	kitchen      *Kitchen
	packaging    *Packaging
	delivery     *Delivery
	notification *Notification
}

func newPizzaOrderFacade() *PizzaOrderFacade {
	fmt.Println("creating pizza order...")
	return &PizzaOrderFacade{
		menu:         &Menu{},
		payment:      &Payment{},
		kitchen:      &Kitchen{},
		packaging:    &Packaging{},
		delivery:     &Delivery{},
		notification: &Notification{},
	}
}

func (p *PizzaOrderFacade) OrderPizza(pizzaType string, address string, amount int) error {
	fmt.Println("\nstarting pizza order process...")

	if err := p.menu.checkAvailability(pizzaType); err != nil {
		return err
	}
	if err := p.payment.processPayment(amount); err != nil {
		return err
	}

	p.kitchen.preparePizza(pizzaType)
	p.packaging.packPizza(pizzaType)
	p.delivery.deliverOrder(address)
	p.notification.sendDeliveryNotification(pizzaType)

	fmt.Println("Pizza order completed successfully!")
	return nil
}
