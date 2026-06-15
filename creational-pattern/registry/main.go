package main

import (
	"fmt"
	"registry-pattern/notifier"
)

type OrderService struct {
	notifierRegistry *notifier.NotifierRegistry
}

func NewOrderService(notiReg *notifier.NotifierRegistry) *OrderService {
	return &OrderService{notifierRegistry: notiReg}
}

func (inst *OrderService) CreateOrder(orderId string, notifierMethod []string) {
	fmt.Printf("Create order %s success\n", orderId)

	for _, method := range notifierMethod {
		notifier, err := inst.notifierRegistry.Get(method)
		if err != nil {
			fmt.Printf("Cannot send notify using method %s\n", method)
		}
		notifier.Send("Create order " + orderId + " success")
	}

}

func main() {
	notifierRegistry := notifier.NewNotifierRegistry()
	notifierRegistry.Register("email", &notifier.EmailNotifier{})
	notifierRegistry.Register("sms", &notifier.SMSNotifier{})

	orderService := NewOrderService(notifierRegistry)

	orderService.CreateOrder("123", []string{"sms", "email"})
}
