package expectations

import "github.com/victormf2/criss/test/runtime"

type Expector interface {
	ToContainAny(t runtime.TestingT, expected ...any)
	ToContainAll(t runtime.TestingT, expected ...any)
	ToEqual(t runtime.TestingT, expected any)
	ToHaveLength(t runtime.TestingT, length int)
	ToPanic(t runtime.TestingT)
}

func NewExpector(value any) Expector {
	return &expector{
		value: value,
	}
}

type expector struct {
	value any
}
