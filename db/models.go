package db

import "time"

type User struct {
	ID           int
	Username     string
	PasswordHash string
	Role         string
}

type OrderView struct {
	OrderID     int
	ClientName  string
	Provider    string
	Service     string
	Price       float64
	Status      string
	StartDate   time.Time
	EndDate     *time.Time
	Title       string
	Description string
}

type LogEntry struct {
	ID        int64
	CreatedAt time.Time
	Actor     string
	Action    string
}
