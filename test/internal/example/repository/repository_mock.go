package repository

import (
	"context"

	"github.com/victormf2/criss/test/gunit"
	tomain "github.com/victormf2/criss/test/internal/example/domain"
	"github.com/victormf2/criss/test/mock"
)

type MockRepository struct {
	MockA                   mock.MockFunction
	MockGetUser             mock.MockFunction
	MockSaveUser            mock.MockFunction
	MockSomethingReturnsInt mock.MockFunction
}

func NewMockRepository() *MockRepository {
	return &MockRepository{
		MockA: mock.NewMockFunction("A", func(_ []string, _ [2]string, _ map[string]int, _ func(a string) int) {
		}),
		MockGetUser: mock.NewMockFunction("GetUser", func(_ context.Context, _ string) (*tomain.User, error) {
			var zero0 *tomain.User
			var zero1 error
			return zero0, zero1
		}),
		MockSaveUser: mock.NewMockFunction("SaveUser", func(_ context.Context, _ *tomain.User) error {
			var zero0 error
			return zero0
		}),
		MockSomethingReturnsInt: mock.NewMockFunction("SomethingReturnsInt", func() int {
			var zero0 int
			return zero0
		}),
	}
}

func (_M *MockRepository) A(n []string, o [2]string, p map[string]int, q func(a string) int) {
	_M.MockA.Call(n, o, p, q)
}

func (_M *MockRepository) GetUser(ctx context.Context, userId string) (*tomain.User, error) {
	_R := _M.MockGetUser.Call(ctx, userId)
	return gunit.As[*tomain.User](_R[0]),
		gunit.As[error](_R[1])
}

func (_M *MockRepository) SaveUser(ctx context.Context, user *tomain.User) error {
	_R := _M.MockSaveUser.Call(ctx, user)
	return gunit.As[error](_R[0])
}

func (_M *MockRepository) SomethingReturnsInt() int {
	_R := _M.MockSomethingReturnsInt.Call()
	return gunit.As[int](_R[0])
}

func (_M *MockRepository) SpyOn(v Repository) {
	_M.MockA.Default(v.A)
	_M.MockGetUser.Default(v.GetUser)
	_M.MockSaveUser.Default(v.SaveUser)
	_M.MockSomethingReturnsInt.Default(v.SomethingReturnsInt)
}

var _ Repository = &MockRepository{}
