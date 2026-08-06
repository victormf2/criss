package matchers

import (
	"context"
	"fmt"

	"github.com/victormf2/criss/test/runtime"
)

type ContextMatcher interface {
	Matcher
}

func NewContextMatcher(ctx context.Context) ContextMatcher {
	return contextMatcher{
		expectedCtx: ctx,
	}
}

type contextMatcher struct {
	expectedCtx context.Context
}

func (a contextMatcher) String() string {
	contextTracker, isContextTracker := getContextTracker(a.expectedCtx)
	if !isContextTracker {
		return "ctx"
	}

	return fmt.Sprintf("ctx(%v)", contextTracker)
}

func (c contextMatcher) Match(actualValue any) MatchResult {
	actualCtx, isContext := actualValue.(context.Context)
	if !isContext {
		return Result.NotMatching(Result.Message(
			"incorrect type",
			"context.Context",
			fmt.Sprintf("%T", actualValue),
		), nil)
	}

	if actualCtx == c.expectedCtx {
		return Result.Matching()
	}

	expectedCtxTracker, isContextTracker := getContextTracker(c.expectedCtx)
	if isContextTracker {
		actualCtxTracker, _ := getContextTracker(actualCtx)
		if actualCtxTracker == expectedCtxTracker {
			return Result.Matching()
		} else {
			return Result.NotMatching(
				Result.Message(
					"ContextMatcher",
					fmt.Sprintf("ctx with tracker: %+v", expectedCtxTracker),
					fmt.Sprintf("ctx with tracker: %+v", actualCtxTracker),
				),
				nil,
			)
		}
	}

	return Result.NotMatching(Result.Message(
		"different contexts",
		c.String(),
		fmt.Sprintf("%+v", actualCtx),
	), nil)
}

func ContextWithTracker(t runtime.TestingT, source string) context.Context {
	// creating unique value for matching ctx identity
	ctxTracker := &contextTracker{
		Source: source,
	}
	ctx := context.Background()
	tWithContext, ok := t.(runtime.TestingTWithContext)
	if ok {
		ctx = tWithContext.Context()
	}
	ctx = context.WithValue(ctx, contextTrackerKey(), ctxTracker)
	return ctx
}

type k int64

func contextTrackerKey() k {
	return k(0)
}

func getContextTracker(ctx context.Context) (*contextTracker, bool) {
	value := ctx.Value(contextTrackerKey())
	if value == nil {
		return nil, false
	}

	contextTracker, isContextTracker := value.(*contextTracker)
	if isContextTracker {
		return contextTracker, true
	}

	return nil, false
}

type contextTracker struct {
	Source string
}

func (c contextTracker) String() string {
	return c.Source
}
