package matchers

import (
	"fmt"
)

type BoolMatcher interface {
	Matcher
}

func NewBoolMatcher() BoolMatcher {
	return boolMatcher{}
}

type boolMatcher struct{}

func (a boolMatcher) String() string {
	return "bool"
}

func (a boolMatcher) Match(actualValue any) MatchResult {
	_, isBool := actualValue.(bool)

	if isBool {
		return Result.Matching()
	} else {
		return Result.NotMatching(Result.Message(
			"incorrect type",
			"bool",
			fmt.Sprintf("%T", actualValue),
		), nil)
	}
}
