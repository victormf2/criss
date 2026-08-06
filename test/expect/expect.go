package expect

import (
	"context"

	"github.com/victormf2/criss/test/expect/expectations"
	"github.com/victormf2/criss/test/runtime"
)

func It(value any) expectations.Expector {
	return expectations.NewExpector(value)
}

func Context(t runtime.TestingT, title string) context.Context {
	ctx := expectations.Context(t, title)
	return ctx
}
