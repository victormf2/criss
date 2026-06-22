package expectations

import (
	"context"

	"github.com/victormf2/criss/test/internal/expect/matchers"
)

func Context(ctx context.Context) context.Context {
	return matchers.ContextWithTracker(ctx)
}
