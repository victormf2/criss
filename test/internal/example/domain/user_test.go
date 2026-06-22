package domain_test

import (
	"testing"

	"github.com/victormf2/criss/test/expect"
	"github.com/victormf2/criss/test/internal/example/domain"
)

func TestUser(t *testing.T) {
	user := domain.User{
		Id:   "123",
		Name: "criss",
	}

	expect.It(user).ToMatch(t, UserMatcher{
		Id:   expect.String().WithLength(3),
		Name: "criss",
	})
}

type UserMatcher struct {
	Id   any
	Name any
}
