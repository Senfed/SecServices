package models

import "time"

type OrderStatus string

const (
	StatusNew       OrderStatus = "Новый"
	StatusInWork    OrderStatus = "В работе"
	StatusDone      OrderStatus = "Завершён"
	StatusCancelled OrderStatus = "Отменён"
)

type Order struct {
	Title       string
	Description string
	Author      string
	Status      OrderStatus
	StartDate   time.Time
	EndDate     time.Time
}
