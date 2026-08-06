package matchers

import (
	"fmt"
	"regexp"
)

type RegexMatcher interface {
	Matcher
}

func NewRegexMatcher(regex *regexp.Regexp) RegexMatcher {
	return regexMatcher{regex: regex}
}

type regexMatcher struct {
	regex *regexp.Regexp
}

func (a regexMatcher) String() string {
	return fmt.Sprintf("string matching /%v/", a.regex)
}

func (a regexMatcher) Match(actualValue any) MatchResult {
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

	if a.regex.MatchString(actualString) {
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
