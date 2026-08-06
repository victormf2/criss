package matchers

import (
	"fmt"
	"regexp"
	"slices"

	"github.com/victormf2/criss/test/internal/x"
	"github.com/victormf2/criss/test/internal/z"
)

type StringMatcher interface {
	Matcher
	WithLength(length int) StringMatcher
	WithMaxLength(max int) StringMatcher
	WithMinLength(min int) StringMatcher
	WithLengthBetween(min int, max int) StringMatcher
	MatchingAny(values ...any) StringMatcher
	MatchingAll(values ...any) StringMatcher
	ContainingAny(values ...any) StringMatcher
	ContainingAll(values ...any) StringMatcher
}

func NewStringMatcher() StringMatcher {
	return stringMatcher{}
}

type stringMatcher struct {
	rules []stringMatchingRule
}

type stringMatchingRule interface {
	fmt.Stringer
	Match(actualString string) MatchResult
}

func (a stringMatcher) String() string {
	if len(a.rules) == 0 {
		return "string"
	}

	return x.Map{
		"string": x.NewLineIndent(
			"\t", z.StringerList[stringMatchingRule](a.rules),
		),
	}.String()
}

func (a stringMatcher) withRule(rule stringMatchingRule) stringMatcher {
	a.rules = append(slices.Clone(a.rules), rule)
	return a
}

// -------
type stringWithLength struct {
	expectedLength int
}

func (s stringWithLength) String() string {
	return fmt.Sprintf("length = %v", s.expectedLength)
}

func (s stringWithLength) Match(actualString string) MatchResult {
	if len(actualString) <= s.expectedLength {
		return Result.Matching()
	}

	return Result.NotMatching(
		Result.Message(
			"invalid length",
			s.String(),
			fmt.Sprint(len(actualString)),
		),
		nil,
	)
}

func (a stringMatcher) WithLength(length int) StringMatcher {
	return a.withRule(stringWithLength{
		expectedLength: length,
	})
}

// -------
type stringWithMaxLength struct {
	expectedMaxLength int
}

func (s stringWithMaxLength) String() string {
	return fmt.Sprintf("length <= %v", s.expectedMaxLength)
}

func (s stringWithMaxLength) Match(actualString string) MatchResult {
	if len(actualString) <= s.expectedMaxLength {
		return Result.Matching()
	}

	return Result.NotMatching(
		Result.Message(
			"invalid length",
			s.String(),
			fmt.Sprint(len(actualString)),
		),
		nil,
	)
}
func (a stringMatcher) WithMaxLength(maxLength int) StringMatcher {
	return a.withRule(stringWithMaxLength{
		expectedMaxLength: maxLength,
	})
}

// -------
type stringWithMinLength struct {
	expectedMinLength int
}

func (s stringWithMinLength) String() string {
	return fmt.Sprintf("length >= %v", s.expectedMinLength)
}

func (s stringWithMinLength) Match(actualString string) MatchResult {
	if len(actualString) >= s.expectedMinLength {
		return Result.Matching()
	}

	return Result.NotMatching(
		Result.Message(
			"invalid length",
			s.String(),
			fmt.Sprint(len(actualString)),
		),
		nil,
	)
}

func (a stringMatcher) WithMinLength(minLength int) StringMatcher {
	return a.withRule(stringWithMinLength{
		expectedMinLength: minLength,
	})
}

// -------
type stringWithLengthBetween struct {
	expectedMinLength int
	expectedMaxLength int
}

func (s stringWithLengthBetween) String() string {
	return fmt.Sprintf("%v <= length <= %v", s.expectedMinLength, s.expectedMaxLength)
}

func (s stringWithLengthBetween) Match(actualString string) MatchResult {
	if s.expectedMinLength <= len(actualString) && len(actualString) <= s.expectedMaxLength {
		return Result.Matching()
	}

	return Result.NotMatching(
		Result.Message(
			"invalid length",
			s.String(),
			fmt.Sprint(len(actualString)),
		),
		nil,
	)
}

func (a stringMatcher) WithLengthBetween(minLength int, maxLength int) StringMatcher {
	return a.withRule(stringWithLengthBetween{
		expectedMinLength: minLength,
		expectedMaxLength: maxLength,
	})
}

// -------
type stringMatchingAny struct {
	expectedValueMatchers []Matcher
}

func (s stringMatchingAny) String() string {
	list := z.StringerList[Matcher](s.expectedValueMatchers)
	return x.Concat("matching any:", x.NewLineIndent("\t", list)).String()
}

func (s stringMatchingAny) Match(actualString string) MatchResult {
	for _, matcher := range s.expectedValueMatchers {
		matchResult := matcher.Match(actualString)
		if matchResult.Matches() {
			return Result.Matching()
		}
	}

	return Result.NotMatching(
		Result.Message(
			"invalid string",
			s.String(),
			actualString,
		),
		nil,
	)
}

func (a stringMatcher) MatchingAny(values ...any) StringMatcher {
	valueMatchers := z.Map(values, z.WithIndex(getPatternMatcher))
	return a.withRule(stringMatchingAny{
		expectedValueMatchers: valueMatchers,
	})
}

// -------
type stringMatchingAll struct {
	expectedValueMatchers []Matcher
}

func (s stringMatchingAll) String() string {
	list := z.StringerList[Matcher](s.expectedValueMatchers)
	return x.Concat("matching all:", x.NewLineIndent("\t", list)).String()
}

func (s stringMatchingAll) Match(actualString string) MatchResult {
	unmatchedMatchers := []Matcher{}
	for _, matcher := range s.expectedValueMatchers {
		matchResult := matcher.Match(actualString)
		if matchResult.Matches() {
		} else {
			unmatchedMatchers = append(unmatchedMatchers, matcher)
		}
	}

	if len(unmatchedMatchers) == 0 {
		return Result.Matching()
	}

	return Result.NotMatching(
		Result.Message(
			"invalid string",
			s.String(),
			x.Map{
				"value": actualString,
				fmt.Sprintf("%d matches not found", len(unmatchedMatchers)): x.NewLineIndent(
					"\t", z.StringerList[Matcher](unmatchedMatchers),
				),
			}.String(),
		),
		nil,
	)
}

func (a stringMatcher) MatchingAll(values ...any) StringMatcher {
	valueMatchers := z.Map(values, z.WithIndex(getPatternMatcher))
	return a.withRule(stringMatchingAll{
		expectedValueMatchers: valueMatchers,
	})
}

// -------

// Alias for Matching
func (a stringMatcher) ContainingAny(values ...any) StringMatcher {
	return a.MatchingAny(values...)
}

// -------

// Alias for MatchingAll
func (a stringMatcher) ContainingAll(values ...any) StringMatcher {
	return a.MatchingAll(values...)
}

// -------

func (a stringMatcher) Match(actualValue any) MatchResult {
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
	failedMatchResults := []MatchResult{}
	for _, rule := range a.rules {
		matchResult := rule.Match(actualString)
		if !matchResult.Matches() {
			failedMatchResults = append(failedMatchResults, matchResult)
		}
	}

	if len(failedMatchResults) == 0 {
		return Result.Matching()
	}

	if len(failedMatchResults) == 1 {
		return failedMatchResults[0]
	}

	return Result.NotMatching(
		Result.Message(
			"invalid string",
			a.String(),
			x.NewLineIndent(
				"\t", z.StringerList[MatchResult](failedMatchResults),
			).String(),
		),
		nil,
	)
}

func getPatternMatcher(value any) Matcher {
	switch v := value.(type) {
	case string:
		return NewSubstringMatcher(v)
	case *regexp.Regexp:
		return NewRegexMatcher(v)
	case Matcher:
		return v
	default:
		panic("expected string or regex")
	}
}
