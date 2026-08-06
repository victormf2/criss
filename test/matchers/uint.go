package matchers

import (
	"fmt"
	"reflect"

	"github.com/victormf2/criss/test/internal/x"
	"github.com/victormf2/criss/test/internal/z"
)

type UintMatcher interface {
	Matcher
	LessThan(value uint64) UintMatcher
	LessThanOrEqualTo(value uint64) UintMatcher
	GreaterThan(value uint64) UintMatcher
	GreaterThanOrEqualTo(value uint64) UintMatcher
}

func NewUintMatcher() UintMatcher {
	return &uintMatcher{}
}

type uintMatcher struct {
	rules []uintMatchingRule
}

type uintMatchingRule interface {
	fmt.Stringer
	Match(actualUint uint64) MatchResult
}

func (a *uintMatcher) String() string {
	if len(a.rules) == 0 {
		return "uint"
	}

	return x.Map{
		"uint": x.NewLineIndent(
			"\t", z.StringerList[uintMatchingRule](a.rules),
		),
	}.String()
}

func (a *uintMatcher) clone() *uintMatcher {
	newMatcher := &uintMatcher{}
	copy(newMatcher.rules, a.rules)
	return newMatcher
}

// -------
type uintLessThan struct {
	expectedMaxValue uint64
}

func (f uintLessThan) String() string {
	return fmt.Sprintf("< %d", f.expectedMaxValue)
}

func (f uintLessThan) Match(actualUint uint64) MatchResult {
	if actualUint < f.expectedMaxValue {
		return Result.Matching()
	}

	return Result.NotMatching(
		Result.Message(
			"not in range",
			f.String(),
			fmt.Sprint(actualUint),
		),
		nil,
	)
}

func (a *uintMatcher) LessThan(maxValue uint64) UintMatcher {
	newMatcher := a.clone()
	newMatcher.rules = append(newMatcher.rules, uintLessThan{
		expectedMaxValue: maxValue,
	})
	return newMatcher
}

// -------

type uintLessThanOrEqualTo struct {
	expectedMaxValue uint64
}

func (f uintLessThanOrEqualTo) String() string {
	return fmt.Sprintf("<= %d", f.expectedMaxValue)
}

func (f uintLessThanOrEqualTo) Match(actualUint uint64) MatchResult {
	if actualUint <= f.expectedMaxValue {
		return Result.Matching()
	}

	return Result.NotMatching(
		Result.Message(
			"not in range",
			f.String(),
			fmt.Sprint(actualUint),
		),
		nil,
	)
}

func (a *uintMatcher) LessThanOrEqualTo(maxValue uint64) UintMatcher {
	newMatcher := a.clone()
	newMatcher.rules = append(newMatcher.rules, uintLessThanOrEqualTo{
		expectedMaxValue: maxValue,
	})
	return newMatcher
}

// -------

type uintGreaterThan struct {
	expectedMinValue uint64
}

func (f uintGreaterThan) String() string {
	return fmt.Sprintf("> %d", f.expectedMinValue)
}

func (f uintGreaterThan) Match(actualUint uint64) MatchResult {
	if actualUint > f.expectedMinValue {
		return Result.Matching()
	}

	return Result.NotMatching(
		Result.Message(
			"not in range",
			f.String(),
			fmt.Sprint(actualUint),
		),
		nil,
	)
}

func (a *uintMatcher) GreaterThan(minValue uint64) UintMatcher {
	newMatcher := a.clone()
	newMatcher.rules = append(newMatcher.rules, uintGreaterThan{
		expectedMinValue: minValue,
	})
	return newMatcher
}

// -------

type uintGreaterThanOrEqual struct {
	expectedMinValue uint64
}

func (f uintGreaterThanOrEqual) String() string {
	return fmt.Sprintf(">= %d", f.expectedMinValue)
}

func (f uintGreaterThanOrEqual) Match(actualUint uint64) MatchResult {
	if actualUint >= f.expectedMinValue {
		return Result.Matching()
	}

	return Result.NotMatching(
		Result.Message(
			"not in range",
			f.String(),
			fmt.Sprint(actualUint),
		),
		nil,
	)
}

func (a *uintMatcher) GreaterThanOrEqualTo(minValue uint64) UintMatcher {
	newMatcher := a.clone()
	newMatcher.rules = append(newMatcher.rules, uintGreaterThanOrEqual{
		expectedMinValue: minValue,
	})
	return newMatcher
}

// -------

func (a *uintMatcher) Match(actualValue any) MatchResult {
	actualUint, isInt := getUint(actualValue)
	if !isInt {
		return Result.NotMatching(Result.Message(
			"incorrect type",
			"uint, uint8, uint16, uint32 or uint64",
			fmt.Sprintf("%T(%v)", actualValue, actualValue),
		), nil)
	}

	failedMatchResults := []MatchResult{}
	for _, rule := range a.rules {
		matchResult := rule.Match(actualUint)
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
			"invalid uint",
			a.String(),
			x.NewLineIndent(
				"\t", z.StringerList[MatchResult](failedMatchResults),
			).String(),
		),
		nil,
	)
}

func getUint(value any) (uint64, bool) {
	rv := reflect.ValueOf(value)
	switch rv.Kind() {
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return rv.Uint(), true
	default:
		return 0, false
	}
}
