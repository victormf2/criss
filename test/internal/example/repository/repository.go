package repository

import (
	"context"
	"strings"

	tomain "github.com/victormf2/criss/test/internal/example/domain"
)

type Repository interface {
	A(n []string, o [2]string, p map[string]int, q func(a string) int)
	GetUser(ctx context.Context, userId string) (*tomain.User, error)
	SaveUser(ctx context.Context, user *tomain.User) error
	SomethingReturnsInt() int
}

func N() string {
	return strings.ToLower("A")
}
