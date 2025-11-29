package externalServices

import (
	"Toutorials/entities"
	"fmt"
)

type EmailService struct{}

func (e EmailService) SendEmail(order *entities.Order) {
	fmt.Printf("Email sent: %v\n", order)
}

func (s *EmailService) SendNotify(receiver int64, message string) {
	fmt.Printf("Email sent To :%d \n message: %s \n", receiver, message)
}

func NewEmailService() *EmailService {
	return &EmailService{}
}
