package mock

import "github.com/victormf2/criss/test/internal/mock"

func NewMockFunction(name string, fn any) MockFunction {
	return mock.NewMockFunction(name, fn)
}
