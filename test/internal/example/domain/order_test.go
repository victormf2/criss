package domain_test

import (
	"testing"
	"time"

	"github.com/victormf2/criss/test/expect"
	"github.com/victormf2/criss/test/internal/example/domain"
)

func TestOrder(t *testing.T) {
	order := domain.Order{
		Id:        domain.OrderId(12),
		CratedAt:  time.Now(),
		UpdatedAt: time.Now(),
		Customer: domain.Customer{
			Id: domain.CustomerId(45),
		},
		Items: []domain.Item{
			{
				Quantity: 12,
			},
			{
				Quantity: 45,
			},
		},
	}

	expect.It(order).ToEqual(t, OrderMatcher{
		Id: 12,
		Customer: CustomerMatcher{
			Id: expect.Int().GreaterThan(70),
		},
		Items: expect.DeepEqual(
			[]ItemMatcher{
				{
					Quantity: 90,
				},
				{
					Quantity: 12,
				},
			},
		),
	})

	// expect.It(order).ToEqual(t, domain.Order{})
}

type OrderMatcher struct {
	Id        any
	CreatedAt any
	UpdatedAt any
	Customer  any
	Items     any
}

type CustomerMatcher struct {
	Id    any
	Name  any
	Email any
}

type ItemMatcher struct {
	Id       any
	Name     any
	Quantity any
}
