package matchers

import (
	"fmt"
	"reflect"
	"slices"

	"github.com/victormf2/criss/test/internal/x"
	"github.com/victormf2/criss/test/internal/z"
)

type IntMatcher interface {
	Matcher
	LessThan(value int64) IntMatcher
	LessThanOrEqualTo(value int64) IntMatcher
	GreaterThan(value int64) IntMatcher
	GreaterThanOrEqualTo(value int64) IntMatcher
}

func NewIntMatcher() IntMatcher {
	return intMatcher{}
}

type intMatcher struct {
	rules []intMatchingRule
}

type intMatchingRule interface {
	fmt.Stringer
	Match(actualInt int64) MatchResult
}

func (a intMatcher) String() string {
	if len(a.rules) == 0 {
		return "int"
	}

	return x.Map{
		"int": x.NewLineIndent(
			"\t", z.StringerList[intMatchingRule](a.rules),
		),
	}.String()
}

func (a intMatcher) withRule(rule intMatchingRule) intMatcher {
	a.rules = append(slices.Clone(a.rules), rule)
	return a
}

// -------
type intLessThan struct {
	expectedMaxValue int64
}

func (f intLessThan) String() string {
	return fmt.Sprintf("< %d", f.expectedMaxValue)
}

func (f intLessThan) Match(actualInt int64) MatchResult {
	if actualInt < f.expectedMaxValue {
		return Result.Matching()
	}

	return Result.NotMatching(
		Result.Message(
			"not in range",
			f.String(),
			fmt.Sprint(actualInt),
		),
		nil,
	)
}

func (a intMatcher) LessThan(maxValue int64) IntMatcher {
	return a.withRule(intLessThan{
		expectedMaxValue: maxValue,
	})
}

// -------

type intLessThanOrEqualTo struct {
	expectedMaxValue int64
}

func (f intLessThanOrEqualTo) String() string {
	return fmt.Sprintf("<= %d", f.expectedMaxValue)
}

func (f intLessThanOrEqualTo) Match(actualInt int64) MatchResult {
	if actualInt <= f.expectedMaxValue {
		return Result.Matching()
	}

	return Result.NotMatching(
		Result.Message(
			"not in range",
			f.String(),
			fmt.Sprint(actualInt),
		),
		nil,
	)
}

func (a intMatcher) LessThanOrEqualTo(maxValue int64) IntMatcher {
	return a.withRule(intLessThanOrEqualTo{
		expectedMaxValue: maxValue,
	})
}

// -------

type intGreaterThan struct {
	expectedMinValue int64
}

func (f intGreaterThan) String() string {
	return fmt.Sprintf("> %d", f.expectedMinValue)
}

func (f intGreaterThan) Match(actualInt int64) MatchResult {
	if actualInt > f.expectedMinValue {
		return Result.Matching()
	}

	return Result.NotMatching(
		Result.Message(
			"not in range",
			f.String(),
			fmt.Sprint(actualInt),
		),
		nil,
	)
}

func (a intMatcher) GreaterThan(minValue int64) IntMatcher {
	return a.withRule(intGreaterThan{
		expectedMinValue: minValue,
	})
}

// -------

type intGreaterThanOrEqual struct {
	expectedMinValue int64
}

func (f intGreaterThanOrEqual) String() string {
	return fmt.Sprintf(">= %d", f.expectedMinValue)
}

func (f intGreaterThanOrEqual) Match(actualInt int64) MatchResult {
	if actualInt >= f.expectedMinValue {
		return Result.Matching()
	}

	return Result.NotMatching(
		Result.Message(
			"not in range",
			f.String(),
			fmt.Sprint(actualInt),
		),
		nil,
	)
}

func (a intMatcher) GreaterThanOrEqualTo(minValue int64) IntMatcher {
	return a.withRule(intGreaterThanOrEqual{
		expectedMinValue: minValue,
	})
}

// -------

func (a intMatcher) Match(actualValue any) MatchResult {
	actualInt, isInt := getInt(actualValue)
	if !isInt {
		return Result.NotMatching(Result.Message(
			"incorrect type",
			"int, int8, int16, int32 or int64",
			fmt.Sprintf("%T(%v)", actualValue, actualValue),
		), nil)
	}

	failedMatchResults := []MatchResult{}
	for _, rule := range a.rules {
		matchResult := rule.Match(actualInt)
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
			"invalid int",
			a.String(),
			x.NewLineIndent(
				"\t", z.StringerList[MatchResult](failedMatchResults),
			).String(),
		),
		nil,
	)
}

func getInt(value any) (int64, bool) {
	rv := reflect.ValueOf(value)
	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return rv.Int(), true
	default:
		return 0, false
	}
}
