package services

import "myapp/models"

const (
	RoleAdmin  = "ADMIN"
	RoleClient = "CLIENT"
)

func CanCreateOrder(u *models.User) bool {
	return u != nil
}

func CanEditOrder(u *models.User) bool {
	return u != nil && u.Role == RoleAdmin
}

func IsAdmin(u *models.User) bool {
	return u != nil && u.Role == RoleAdmin
}
