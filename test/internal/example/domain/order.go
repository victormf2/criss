package domain

import "time"

type OrderId int
type Order struct {
	Id        OrderId
	CratedAt  time.Time
	UpdatedAt time.Time
	Customer  Customer
	Items     []Item
}

type CustomerId int
type Customer struct {
	Id    CustomerId
	Name  string
	Email string
}

type ItemId int
type Item struct {
	Id       ItemId
	Name     string
	Quantity int
}
