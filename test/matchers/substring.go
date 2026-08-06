package matchers

import (
	"fmt"
	"strings"
)

type SubstringMatcher interface {
	Matcher
}

func NewSubstringMatcher(substring string) SubstringMatcher {
	return substringMatcher{substring: substring}
}

type substringMatcher struct {
	substring string
}

func (a substringMatcher) String() string {
	return fmt.Sprintf("containing \"%s\"", a.substring)
}

func (a substringMatcher) Match(actualValue any) MatchResult {
	actualString, isString := actualValue.(string)
	if !isString {
		return Result.NotMatching(
			Result.Message(
				"incorrect type",
				"string",
				fmt.Sprintf("%T(%v)", actualValue, actualValue),
			),
			nil,
		)
	}
	if strings.Contains(actualString, a.substring) {
		return Result.Matching()
	}

	return Result.NotMatching(
		Result.Message(
			"invalid string",
			a.String(),
			actualString,
		),
		nil,
	)
}
