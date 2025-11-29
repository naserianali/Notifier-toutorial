package main

import (
	"Toutorials/entities"
	"Toutorials/services"
)

func main() {
	order := entities.Order{
		Id:               1,
		UserFullName:     "Ali Naserian",
		UserId:           12,
		Price:            100,
		Status:           false,
		NotificationType: entities.Email,
	}
	order2 := entities.Order{
		Id:               2,
		UserFullName:     "AKbar",
		UserId:           4,
		Price:            1200,
		Status:           false,
		NotificationType: entities.Sms,
	}
	orderService := services.NewOrderService()
	orderService.CreateOrder(&order)
	orderService = services.NewOrderService()
	orderService.CreateOrder(&order2)
}
