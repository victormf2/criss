package matchers

import "fmt"

type NilMatcher interface {
	Matcher
}

func NewNilMatcher() NilMatcher {
	return nilMatcher{}
}

type nilMatcher struct{}

func (n nilMatcher) Match(actualValue any) MatchResult {
	if actualValue == nil {
		return Result.Matching()
	}
	return Result.NotMatching(
		Result.Message(
			"not equal",
			"nil",
			fmt.Sprint(actualValue),
		),
		nil,
	)
}

func (n nilMatcher) String() string {
	panic("unimplemented")
}

var _ NilMatcher = nilMatcher{}
