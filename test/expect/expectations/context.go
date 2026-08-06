package expectations

import (
	"context"

	"github.com/victormf2/criss/test/matchers"
	"github.com/victormf2/criss/test/runtime"
)

func Context(t runtime.TestingT, source string) context.Context {
	return matchers.ContextWithTracker(t, source)
}
