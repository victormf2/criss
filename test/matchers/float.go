package matchers

import (
	"fmt"
	"slices"

	"github.com/victormf2/criss/test/internal/x"
	"github.com/victormf2/criss/test/internal/z"
)

type FloatMatcher interface {
	Matcher
	LessThan(value float64) FloatMatcher
	LessThanOrEqualTo(value float64) FloatMatcher
	GreaterThan(value float64) FloatMatcher
	GreaterThanOrEqualTo(value float64) FloatMatcher
	CloseTo(expectedValue float64, tolerance float64) FloatMatcher
	Match(actualValue any) MatchResult
}

func NewFloatMatcher() FloatMatcher {
	return floatMatcher{}
}

type floatMatcher struct {
	rules []floatMatchingRule
}

type floatMatchingRule interface {
	fmt.Stringer
	Match(actualFloat float64) MatchResult
}

func (a floatMatcher) String() string {
	if len(a.rules) == 0 {
		return "float"
	}

	return x.Map{
		"float": x.NewLineIndent(
			"\t", z.StringerList[floatMatchingRule](a.rules),
		),
	}.String()
}

func (a floatMatcher) withRule(rule floatMatchingRule) floatMatcher {
	a.rules = append(slices.Clone(a.rules), rule)
	return a
}

// -------
type floatLessThan struct {
	expectedMaxValue float64
}

func (f floatLessThan) String() string {
	return fmt.Sprintf("< %f", f.expectedMaxValue)
}

func (f floatLessThan) Match(actualFloat float64) MatchResult {
	if actualFloat < f.expectedMaxValue {
		return Result.Matching()
	}

	return Result.NotMatching(
		Result.Message(
			"not in range",
			f.String(),
			fmt.Sprint(actualFloat),
		),
		nil,
	)
}

func (a floatMatcher) LessThan(maxValue float64) FloatMatcher {
	return a.withRule(floatLessThan{
		expectedMaxValue: maxValue,
	})
}

// -------

type floatLessThanOrEqualTo struct {
	expectedMaxValue float64
}

func (f floatLessThanOrEqualTo) String() string {
	return fmt.Sprintf("<= %f", f.expectedMaxValue)
}

func (f floatLessThanOrEqualTo) Match(actualFloat float64) MatchResult {
	if actualFloat <= f.expectedMaxValue {
		return Result.Matching()
	}

	return Result.NotMatching(
		Result.Message(
			"not in range",
			f.String(),
			fmt.Sprint(actualFloat),
		),
		nil,
	)
}

func (a floatMatcher) LessThanOrEqualTo(maxValue float64) FloatMatcher {
	return a.withRule(floatLessThanOrEqualTo{
		expectedMaxValue: maxValue,
	})
}

// -------

type floatGreaterThan struct {
	expectedMinValue float64
}

func (f floatGreaterThan) String() string {
	return fmt.Sprintf("> %f", f.expectedMinValue)
}

func (f floatGreaterThan) Match(actualFloat float64) MatchResult {
	if actualFloat > f.expectedMinValue {
		return Result.Matching()
	}

	return Result.NotMatching(
		Result.Message(
			"not in range",
			f.String(),
			fmt.Sprint(actualFloat),
		),
		nil,
	)
}

func (a floatMatcher) GreaterThan(minValue float64) FloatMatcher {
	return a.withRule(floatGreaterThan{
		expectedMinValue: minValue,
	})
}

// -------

type floatGreaterThanOrEqual struct {
	expectedMinValue float64
}

func (f floatGreaterThanOrEqual) String() string {
	return fmt.Sprintf(">= %f", f.expectedMinValue)
}

func (f floatGreaterThanOrEqual) Match(actualFloat float64) MatchResult {
	if actualFloat >= f.expectedMinValue {
		return Result.Matching()
	}

	return Result.NotMatching(
		Result.Message(
			"not in range",
			f.String(),
			fmt.Sprint(actualFloat),
		),
		nil,
	)
}

func (a floatMatcher) GreaterThanOrEqualTo(minValue float64) FloatMatcher {
	return a.withRule(floatGreaterThanOrEqual{
		expectedMinValue: minValue,
	})
}

// -------

type floatCloseTo struct {
	expectedValue float64
	tolerance     float64
}

func (f floatCloseTo) String() string {
	return fmt.Sprintf("%f ±%f", f.expectedValue, f.tolerance)
}

func (f floatCloseTo) Match(actualFloat float64) MatchResult {
	lowerBound := f.expectedValue - f.tolerance
	upperBound := f.expectedValue + f.tolerance
	if actualFloat >= lowerBound && actualFloat <= upperBound {
		return Result.Matching()
	}

	return Result.NotMatching(
		Result.Message(
			"not close",
			f.String(),
			fmt.Sprint(actualFloat),
		),
		nil,
	)
}

func (a floatMatcher) CloseTo(value float64, tolerance float64) FloatMatcher {
	return a.withRule(floatCloseTo{
		expectedValue: value,
		tolerance:     tolerance,
	})
}

// -------

func (a floatMatcher) Match(actualValue any) MatchResult {
	actualFloat, isFloat := getFloat(actualValue)
	if !isFloat {
		return Result.NotMatching(Result.Message(
			"incorrect type",
			"float32 or float64",
			fmt.Sprintf("%T(%v)", actualValue, actualValue),
		), nil)
	}

	failedMatchResults := []MatchResult{}
	for _, rule := range a.rules {
		matchResult := rule.Match(actualFloat)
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
			"invalid float",
			a.String(),
			x.NewLineIndent(
				"\t", z.StringerList[MatchResult](failedMatchResults),
			).String(),
		),
		nil,
	)
}

func getFloat(value any) (float64, bool) {
	switch v := value.(type) {
	case float32:
		return float64(v), true
	case float64:
		return v, true
	default:
		return 0, false
	}
}
