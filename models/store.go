package models

var Users = []User{
	{Username: "admin", Role: "ADMIN"},
	{Username: "client", Role: "CLIENT"},
}

var CurrentUser *User

var Orders []Order
