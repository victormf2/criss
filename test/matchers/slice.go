package matchers

import (
	"fmt"
	"reflect"
	"slices"

	"github.com/victormf2/criss/test/internal/x"
	"github.com/victormf2/criss/test/internal/z"
)

type SliceMatcher interface {
	Matcher
	WithLength(length int) SliceMatcher
	WithMaxLength(max int) SliceMatcher
	WithMinLength(min int) SliceMatcher
	WithLengthBetween(min int, max int) SliceMatcher
	ContainingAny(values ...any) SliceMatcher
	ContainingAll(values ...any) SliceMatcher
}

func NewSliceMatcher() SliceMatcher {
	return &sliceMatcher{}
}

type sliceMatcher struct {
	rules []sliceMatchingRule
}

type sliceMatchingRule interface {
	fmt.Stringer
	Match(actualSliceReflect reflect.Value) MatchResult
}

func (a sliceMatcher) String() string {
	if len(a.rules) == 0 {
		return "slice or array"
	}

	if len(a.rules) == 1 {
		sliceEqual, ok := a.rules[0].(sliceDeepEqual)
		if ok {
			return sliceEqual.String()
		}
		sliceNil, ok := a.rules[0].(sliceNil)
		if ok {
			return sliceNil.String()
		}
	}
	return x.Map{
		"slice or array": x.NewLineIndent(
			"\t", z.StringerList[sliceMatchingRule](a.rules),
		),
	}.String()
}

func (a sliceMatcher) withRule(rule sliceMatchingRule) sliceMatcher {
	a.rules = append(slices.Clone(a.rules), rule)
	return a
}

type sliceWithLength struct {
	expectedLength int
}

func (s sliceWithLength) String() string {
	return fmt.Sprintf("length = %v", s.expectedLength)
}

func (s sliceWithLength) Match(actualSliceReflect reflect.Value) MatchResult {
	if actualSliceReflect.Len() == s.expectedLength {
		return Result.Matching()
	}

	return Result.NotMatching(
		Result.Message(
			"invalid length",
			s.String(),
			fmt.Sprint(actualSliceReflect.Len()),
		),
		nil,
	)
}

func (a sliceMatcher) WithLength(length int) SliceMatcher {
	return a.withRule(sliceWithLength{
		expectedLength: length,
	})
}

// --------

type sliceWithMaxLength struct {
	expectedMaxLength int
}

func (s sliceWithMaxLength) String() string {
	return fmt.Sprintf("length <= %v", s.expectedMaxLength)
}

func (s sliceWithMaxLength) Match(actualSliceReflect reflect.Value) MatchResult {
	if actualSliceReflect.Len() <= s.expectedMaxLength {
		return Result.Matching()
	}

	return Result.NotMatching(
		Result.Message(
			"invalid length",
			s.String(),
			fmt.Sprint(actualSliceReflect.Len()),
		),
		nil,
	)
}

func (a sliceMatcher) WithMaxLength(maxLength int) SliceMatcher {
	return a.withRule(sliceWithMaxLength{
		expectedMaxLength: maxLength,
	})
}

// --------

type sliceWithMinLength struct {
	expectedMinLength int
}

func (s sliceWithMinLength) String() string {
	return fmt.Sprintf("length >= %v", s.expectedMinLength)
}

func (s sliceWithMinLength) Match(actualSliceReflect reflect.Value) MatchResult {
	if actualSliceReflect.Len() >= s.expectedMinLength {
		return Result.Matching()
	}

	return Result.NotMatching(
		Result.Message(
			"invalid length",
			s.String(),
			fmt.Sprint(actualSliceReflect.Len()),
		),
		nil,
	)
}

func (a sliceMatcher) WithMinLength(minLength int) SliceMatcher {
	return a.withRule(sliceWithMinLength{
		expectedMinLength: minLength,
	})
}

// --------

type sliceWithLengthBetween struct {
	expectedMaxLength int
	expectedMinLength int
}

func (s sliceWithLengthBetween) String() string {
	return fmt.Sprintf("%v <= length <= %v", s.expectedMinLength, s.expectedMaxLength)
}

func (s sliceWithLengthBetween) Match(actualSliceReflect reflect.Value) MatchResult {
	if s.expectedMinLength <= actualSliceReflect.Len() && actualSliceReflect.Len() <= s.expectedMaxLength {
		return Result.Matching()
	}

	return Result.NotMatching(
		Result.Message(
			"invalid length",
			s.String(),
			fmt.Sprint(actualSliceReflect.Len()),
		),
		nil,
	)
}

func (a sliceMatcher) WithLengthBetween(minLength int, maxLength int) SliceMatcher {
	return a.withRule(sliceWithLengthBetween{
		expectedMinLength: minLength,
		expectedMaxLength: maxLength,
	})
}

// --------

type sliceContainingAny struct {
	expectedValueMatchers []Matcher
}

func (s sliceContainingAny) String() string {
	list := z.StringerList[Matcher](s.expectedValueMatchers)
	return x.Concat("containing any:", x.NewLineIndent("\t", list)).String()
}

func (s sliceContainingAny) Match(actualSliceReflect reflect.Value) MatchResult {
	for _, matcher := range s.expectedValueMatchers {
		matchResult, _ := matchAnyItemInSlice(matcher, actualSliceReflect)
		if matchResult.Matches() {
			return Result.Matching()
		}
	}

	actualValues := make([]any, actualSliceReflect.Len())
	for i := 0; i < actualSliceReflect.Len(); i++ {
		element := actualSliceReflect.Index(i).Interface()
		actualValues[i] = element
	}

	return Result.NotMatching(
		Result.Message(
			"invalid slice",
			s.String(),
			x.List(actualValues...).String(),
		),
		nil,
	)
}

func (a sliceMatcher) ContainingAny(values ...any) SliceMatcher {
	valueMatchers := z.Map(values, z.WithIndex(getSliceElementMatcher))
	return a.withRule(sliceContainingAny{
		expectedValueMatchers: valueMatchers,
	})
}

// --------

type sliceContainingAll struct {
	expectedValueMatchers []Matcher
}

func (s sliceContainingAll) String() string {
	list := z.StringerList[Matcher](s.expectedValueMatchers)
	return x.Concat("containing all:", x.NewLineIndent("\t", list)).String()
}

func (s sliceContainingAll) Match(actualSliceReflect reflect.Value) MatchResult {
	unmatchedMatchers := []Matcher{}
	matchedIndices := map[int]bool{}
	matchedMatchers := []Matcher{}
	for _, matcher := range s.expectedValueMatchers {
		matchResult, matchIndex := matchAnyItemInSlice(matcher, actualSliceReflect)
		if matchResult.Matches() {
			matchedMatchers = append(matchedMatchers, matcher)
			matchedIndices[matchIndex] = true
		} else {
			unmatchedMatchers = append(unmatchedMatchers, matcher)
		}
	}

	if len(unmatchedMatchers) == 0 {
		return Result.Matching()
	}

	unmatchedValues := []any{}
	for i := 0; i < actualSliceReflect.Len(); i++ {
		if !matchedIndices[i] {
			element := actualSliceReflect.Index(i).Interface()
			unmatchedValues[i] = element
		}
	}

	return Result.NotMatching(
		Result.Message(
			"invalid slice",
			s.String(),
			x.Map{
				fmt.Sprintf("%d expected items not found", len(unmatchedMatchers)): x.NewLineIndent(
					"\t", z.StringerList[Matcher](unmatchedMatchers),
				),
				fmt.Sprintf("%d actual items not matched", len(unmatchedValues)): x.NewLineIndent(
					"\t", x.List(unmatchedValues...),
				),
			}.String(),
		),
		nil,
	)
}

func (a sliceMatcher) ContainingAll(values ...any) SliceMatcher {
	valueMatchers := z.Map(values, z.WithIndex(getSliceElementMatcher))
	return a.withRule(sliceContainingAll{
		expectedValueMatchers: valueMatchers,
	})
}

// --------

type sliceDeepEqual struct {
	expectedValueMatchers []Matcher
}

func (s sliceDeepEqual) String() string {
	return x.Concat("[", x.NewLineIndent(
		"\t", x.Join(",\n", s.expectedValueMatchers),
	), "]").String()
}

func (s sliceDeepEqual) Match(actualSliceReflect reflect.Value) MatchResult {
	if len(s.expectedValueMatchers) != actualSliceReflect.Len() {
		return Result.NotMatching(
			Result.Message(
				"not equal",
				fmt.Sprintf("slice or array with length %d", len(s.expectedValueMatchers)),
				fmt.Sprintf("length %d", actualSliceReflect.Len()),
			),
			nil,
		)
	}

	problemsByField := map[any]MatchResult{}
	for i, matcher := range s.expectedValueMatchers {
		actualValue := actualSliceReflect.Index(i).Interface()
		matchResult := matcher.Match(actualValue)
		if !matchResult.Matches() {
			problemsByField[i] = matchResult
		}
	}

	if len(problemsByField) == 0 {
		return Result.Matching()
	}

	return Result.NotMatching(z.StringerValue("slices not equal"), problemsByField)
}

func (a sliceMatcher) DeepEqual(value any) SliceMatcher {
	sliceReflect, isSlice := getSlice(value)
	if !isSlice {
		panic("only DeepEqual to slices, arrays or nil accepted here")
	}
	if sliceReflect.IsNil() || sliceReflect.Len() == 0 {
		a.rules = []sliceMatchingRule{sliceNil{}}
		return a
	}
	values := make([]any, sliceReflect.Len())
	for i := 0; i < sliceReflect.Len(); i++ {
		element := sliceReflect.Index(i).Interface()
		values[i] = element
	}

	valueMatchers := z.Map(values, z.WithIndex(getSliceElementMatcher))
	a.rules = []sliceMatchingRule{sliceDeepEqual{
		expectedValueMatchers: valueMatchers,
	}}
	return a
}

// --------

type sliceNil struct {
	expectedValueMatchers []Matcher
}

func (s sliceNil) String() string {
	return "nil"
}

func (s sliceNil) Match(actualSliceReflect reflect.Value) MatchResult {
	if actualSliceReflect.IsNil() || actualSliceReflect.Len() == 0 {
		return Result.Matching()
	}

	return Result.NotMatching(
		Result.Message(
			"not equal",
			s.String(),
			fmt.Sprint(actualSliceReflect.Interface()),
		),
		nil,
	)
}

func getSliceElementMatcher(value any) Matcher {
	switch v := value.(type) {
	case Matcher:
		return v
	default:
		return NewDeepEqualMatcher(value)
	}
}

func (a sliceMatcher) Match(actualValue any) MatchResult {
	actualSliceReflect, isSlice := getSlice(actualValue)
	if !isSlice {
		return Result.NotMatching(
			Result.Message(
				"invalid type",
				"slice or array",
				fmt.Sprintf("%T(%v)", actualValue, actualValue),
			),
			nil,
		)
	}

	if actualSliceReflect.IsNil() {
		actualSliceReflect = reflect.ValueOf([]any{})
	}

	failedMatchResults := []MatchResult{}
	for _, rule := range a.rules {
		matchResult := rule.Match(actualSliceReflect)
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
			"invalid slice",
			a.String(),
			x.NewLineIndent(
				"\t", z.StringerList[MatchResult](failedMatchResults),
			).String(),
		),
		nil,
	)
}

func matchAnyItemInSlice(matcher Matcher, sliceReflect reflect.Value) (MatchResult, int) {
	for i := 0; i < sliceReflect.Len(); i++ {
		element := sliceReflect.Index(i).Interface()
		matchResult := matcher.Match(element)
		if matchResult.Matches() {
			return Result.Matching(), i
		}
	}

	return Result.NotMatching(
		Result.Message(
			"no matching value",
			matcher.String(),
			"slice with no matching values",
		),
		nil,
	), -1
}

func getSlice(value any) (reflect.Value, bool) {
	var zeroValue reflect.Value
	sliceReflect := reflect.ValueOf(value)
	if sliceReflect.IsNil() ||
		sliceReflect.Kind() == reflect.Array ||
		sliceReflect.Kind() == reflect.Slice {
		return sliceReflect, true
	}
	return zeroValue, false
}
