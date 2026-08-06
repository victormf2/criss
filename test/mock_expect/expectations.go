package mock_expect

import (
	"github.com/victormf2/criss/test/mock"
	"github.com/victormf2/criss/test/runtime"
)

type Expector interface {
	ToHaveBeenCalled(t runtime.TestingT, callMatchers ...CallMatcher)
}

type expector struct {
	mockFunction mock.MockFunction
}

func It(mockFunction mock.MockFunction) Expector {
	return &expector{
		mockFunction: mockFunction,
	}
}
