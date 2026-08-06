package matchers

type AnyMatcher interface {
	Matcher
}

func NewAnyMatcher() AnyMatcher {
	return anyMatcher{}
}

type anyMatcher struct{}

func (a anyMatcher) String() string {
	return "anything"
}

func (a anyMatcher) Match(actualValue any) MatchResult {
	return Result.Matching()
}
