package mock_expect

import (
	"strings"

	"github.com/victormf2/criss/test/runtime"
)

func (e *expector) ToHaveBeenCalled(t runtime.TestingT, callMatchers ...CallMatcher) {
	t.Helper()

	if callMatchers == nil {
		callMatchers = []CallMatcher{
			NewCallMatcher(),
		}
	}

	errors := []string{}
	for _, matcher := range callMatchers {
		matchResult := matcher.Match(e.mockFunction)
		if !matchResult.Matches() {
			errors = append(errors, matchResult.String())
		}
	}

	if len(errors) > 0 {
		message := strings.Join(errors, "\n")
		t.Fatal(message)
	}
}
