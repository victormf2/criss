package matchers

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/victormf2/criss/test/internal/expect"
)

func NewSliceMatcher() expect.SliceMatcher {
	return &sliceMatcher{}
}

type sliceMatcher struct {
	minLength        *int
	maxLength        *int
	matchNil         bool
	matchInOrder     bool
	matchAll         bool
	expectedElements []expect.Matcher
}

func (a *sliceMatcher) clone() *sliceMatcher {
	newMatcher := &sliceMatcher{
		minLength:        a.minLength,
		maxLength:        a.maxLength,
		matchInOrder:     a.matchInOrder,
		matchAll:         a.matchAll,
		matchNil:         a.matchNil,
		expectedElements: make([]expect.Matcher, len(a.expectedElements)),
	}
	copy(newMatcher.expectedElements, a.expectedElements)
	return newMatcher
}

func (a *sliceMatcher) WithLength(length int) expect.SliceMatcher {
	newMatcher := a.clone()
	newMatcher.minLength = &length
	newMatcher.maxLength = &length
	return newMatcher
}

func (a *sliceMatcher) WithMaxLength(max int) expect.SliceMatcher {
	newMatcher := a.clone()
	newMatcher.maxLength = &max
	return newMatcher
}

func (a *sliceMatcher) WithMinLength(min int) expect.SliceMatcher {
	newMatcher := a.clone()
	newMatcher.minLength = &min
	return newMatcher
}

func (a *sliceMatcher) WithLengthBetween(min int, max int) expect.SliceMatcher {
	newMatcher := a.clone()
	newMatcher.minLength = &min
	newMatcher.maxLength = &max
	return newMatcher
}

func (a *sliceMatcher) ContainingAny(values ...any) expect.SliceMatcher {
	newMatcher := a.containing(false, false, values)
	return newMatcher
}

func (a *sliceMatcher) ContainingAll(values ...any) expect.SliceMatcher {
	newMatcher := a.containing(true, false, values)
	return newMatcher
}

func (a *sliceMatcher) matching(value any) expect.SliceMatcher {
	if value == nil {
		newMatcher := a.clone()
		newMatcher.matchNil = true
		return newMatcher
	}
	sliceValue, ok := getSlice(value)
	if !ok {
		panic("Matching only accept nil, arrays and alices")
	}
	elements := make([]any, sliceValue.Len())
	for i := range sliceValue.Len() {
		elements[i] = sliceValue.Index(i).Interface()
	}
	newMatcher := a.WithLength(sliceValue.Len()).(*sliceMatcher).containing(true, true, elements)
	return newMatcher
}

func (a *sliceMatcher) containing(matchAll bool, matchInOrder bool, expectedElements []any) *sliceMatcher {
	elementMatchers := []expect.Matcher{}
	for _, element := range expectedElements {
		matcher := getSliceElementMatcher(element)
		elementMatchers = append(elementMatchers, matcher)
	}

	newMatcher := a.clone()
	newMatcher.expectedElements = elementMatchers
	newMatcher.matchAll = matchAll
	newMatcher.matchInOrder = matchInOrder
	return newMatcher
}

func getSliceElementMatcher(value any) expect.Matcher {
	switch v := value.(type) {
	case expect.Matcher:
		return v
	default:
		return NewGeneralMatcher(value)
	}
}

func (a *sliceMatcher) Match(value any) expect.MatchResult {
	if value == nil {
		if a.matchNil {
			return expect.Matches()
		}
		return expect.DoesNotMatch("Expected type slice or array, but got nil", nil)
	}
	sliceValue, ok := getSlice(value)
	if !ok {
		return expect.DoesNotMatch(fmt.Sprintf("Expected type slice or array, but got %T", value), nil)
	}

	if a.minLength != nil && sliceValue.Len() < *a.minLength {
		return expect.DoesNotMatch(fmt.Sprintf("Expected slice length >= %d, but got %d", *a.minLength, sliceValue.Len()), nil)
	}
	if a.maxLength != nil && sliceValue.Len() > *a.maxLength {
		return expect.DoesNotMatch(fmt.Sprintf("Expected slice length <= %d, but got %d", *a.maxLength, sliceValue.Len()), nil)
	}

	if len(a.expectedElements) == 0 {
		return expect.Matches()
	}

	if a.matchInOrder {
		return a.matchItemsInOrder(sliceValue)
	}

	return a.matchItemsOutOfOrder(sliceValue)
}

func (a *sliceMatcher) matchItemsInOrder(sliceValue reflect.Value) expect.MatchResult {
	if sliceValue.Kind() != reflect.Array && sliceValue.Kind() != reflect.Slice {
		panic("expected an array or slice")
	}

	if len(a.expectedElements) != sliceValue.Len() {
		message := fmt.Sprintf("expected length %d, but got %d", len(a.expectedElements), sliceValue.Len())
		return expect.DoesNotMatch(message, nil)
	}

	problemsByField := map[any]expect.MatchResult{}
	for elementIndex, elementMatcher := range a.expectedElements {
		element := sliceValue.Index(elementIndex).Interface()
		elementMatchResult := elementMatcher.Match(element)
		if elementMatchResult.Matches() {
			continue
		}
		problemsByField[elementIndex] = elementMatchResult
	}

	if len(problemsByField) > 0 {
		return expect.DoesNotMatch("items not found", problemsByField)
	}

	return expect.Matches()
}

func (a *sliceMatcher) matchItemsOutOfOrder(sliceValue reflect.Value) expect.MatchResult {
	if sliceValue.Kind() != reflect.Array && sliceValue.Kind() != reflect.Slice {
		panic("expected an array or slice")
	}

	elementsNotMatched := []expect.Matcher{}
	for _, elementMatcher := range a.expectedElements {
		elementMatchResult := a.matchSomeElementInSlice(sliceValue, elementMatcher)
		if elementMatchResult.Matches() {
			if !a.matchAll {
				break
			}
			continue
		}
		elementsNotMatched = append(elementsNotMatched, elementMatcher)
	}

	if len(elementsNotMatched) > 0 {
		if a.matchAll || len(elementsNotMatched) == len(a.expectedElements) {
			matchersFormattedList := []string{}
			for _, matcher := range elementsNotMatched {
				matchersFormattedList = append(matchersFormattedList, fmt.Sprintf("\t- %v", matcher))
			}
			message := fmt.Sprintf("Expected to contain:\n%s", strings.Join(matchersFormattedList, "\n"))
			return expect.DoesNotMatch(message, nil)
		}
	}

	return expect.Matches()
}

func (a *sliceMatcher) matchSomeElementInSlice(sliceValue reflect.Value, elementMatcher expect.Matcher) expect.MatchResult {
	matched := false
	for i := range sliceValue.Len() {
		element := sliceValue.Index(i).Interface()
		matchResult := elementMatcher.Match(element)
		if matchResult.Matches() {
			matched = true
			break
		}
	}
	if !matched {
		return expect.DoesNotMatch("", nil)
	}
	return expect.Matches()
}

func getSlice(value any) (reflect.Value, bool) {
	var zeroValue reflect.Value
	if value == nil {
		return zeroValue, false
	}
	sliceValue := reflect.ValueOf(value)
	if sliceValue.Kind() != reflect.Array && sliceValue.Kind() != reflect.Slice {
		return zeroValue, false
	}
	return sliceValue, true
}
