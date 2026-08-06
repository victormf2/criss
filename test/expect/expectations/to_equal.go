package expectations

import (
	"github.com/victormf2/criss/test/matchers"
	"github.com/victormf2/criss/test/runtime"
)

func (e *expector) ToEqual(t runtime.TestingT, expected any) {
	t.Helper()

	actual := e.value

	matchResult := matchers.NewDeepEqualMatcher(expected).Match(actual)
	if !matchResult.Matches() {
		t.Fatal(matchResult.String())
	}
}
