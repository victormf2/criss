package matchers

type Matcher interface {
	Match(actualValue any) MatchResult
	// A string representation of the matcher expectation
	String() string
}
