package entities

type Order struct {
	Id               int64
	UserFullName     string
	UserId           int64
	Price            int64
	Status           bool
	NotificationType NotificationType
}
