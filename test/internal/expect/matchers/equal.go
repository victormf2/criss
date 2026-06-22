package matchers

import (
	"fmt"
	"reflect"

	"github.com/victormf2/criss/test/internal/expect"
)

func NewEqualMatcher(expected any) expect.EqualMatcher {
	return &equalMatcher{expected: expected}
}

type equalMatcher struct {
	expected any
}

func (e *equalMatcher) Match(value any) expect.MatchResult {
	if !reflect.DeepEqual(e.expected, value) {
		return expect.DoesNotMatch(fmt.Sprintf("Expected %T(%+v), but got %T(%+v)", e.expected, e.expected, value, value), nil)
	}
	return expect.Matches()
}
