package externalServices

import (
	"Toutorials/entities"
	"fmt"
)

type SmsService struct{}

func (e SmsService) SendSms(order *entities.Order) {
	fmt.Printf("Sms sent: %v\n", order)
}

func (s *SmsService) SendNotify(receiver int64, message string) {
	fmt.Printf("Sms sent To :%d \n message: %s \n", receiver, message)
}

func NewSmsService() *SmsService {
	return &SmsService{}
}
