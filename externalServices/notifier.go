package externalServices

import "Toutorials/entities"

type Notifier interface {
	SendNotify(receiver int64, message string)
}

func NewNotifier(notificationType entities.NotificationType) Notifier {
	switch notificationType {
	case entities.Sms:
		return NewSmsService()
	case entities.Email:
		return NewEmailService()
	default:
		return nil
	}
}
