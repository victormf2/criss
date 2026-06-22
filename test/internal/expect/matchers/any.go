package matchers

import "github.com/victormf2/criss/test/internal/expect"

func NewAnyMatcher() expect.AnyMatcher {
	return &anyMatcher{}
}

type anyMatcher struct{}

func (a *anyMatcher) Match(value any) expect.MatchResult {
	return expect.Matches()
}
