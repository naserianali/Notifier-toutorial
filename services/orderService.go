package services

import (
	"Toutorials/entities"
	"Toutorials/externalServices"
	"fmt"
)

type OrderService struct {
	Notifier externalServices.Notifier
}

func (o *OrderService) CreateOrder(order *entities.Order) *entities.Order {
	fmt.Printf("Order created %v\n\n", order)
	o.Notifier = externalServices.NewNotifier(order.NotificationType)
	o.Notifier.SendNotify(order.UserId, "Order Created")
	return order
}

func NewOrderService() *OrderService {
	return &OrderService{}
}
