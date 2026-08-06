package matchers

import (
	"context"
	"fmt"
	"reflect"
)

type DeepEqualMatcher interface {
	Matcher
}

func NewDeepEqualMatcher(expected any) DeepEqualMatcher {
	if expected == nil {
		return deepEqualMatcher{
			underlyingMatcher: NewNilMatcher(),
		}
	}

	expectedCtx, isContext := expected.(context.Context)
	if isContext {
		return deepEqualMatcher{
			underlyingMatcher: NewContextMatcher(expectedCtx),
		}
	}

	// Dereference pointers
	expectedReflect := reflect.ValueOf(expected)
	if expectedReflect.Kind() == reflect.Ptr {
		expectedReflect = expectedReflect.Elem()
	}

	switch expectedReflect.Kind() {
	case reflect.Struct:
		return deepEqualMatcher{
			underlyingMatcher: (structMatcher{}).DeepEqual(expected),
		}
	case reflect.Map:
		return deepEqualMatcher{
			underlyingMatcher: (mapMatcher{}).DeepEqual(expected),
		}
	case reflect.Array, reflect.Slice:
		return deepEqualMatcher{
			underlyingMatcher: (sliceMatcher{}).DeepEqual(expected),
		}
	default:
		return deepEqualMatcher{
			underlyingMatcher: (strictEqualMatcher{}),
		}
	}
}

type deepEqualMatcher struct {
	underlyingMatcher Matcher
}

func (e deepEqualMatcher) String() string {
	return e.underlyingMatcher.String()
}

func (e deepEqualMatcher) Match(actualValue any) MatchResult {
	return e.underlyingMatcher.Match(actualValue)
}

type StrictEqualMatcher interface {
	Matcher
}

func NewStrictEqualMatcher(expected any) StrictEqualMatcher {
	return strictEqualMatcher{expected: expected}
}

type strictEqualMatcher struct {
	expected any
}

func (s strictEqualMatcher) String() string {
	return fmt.Sprintf("%+v", s.expected)
}

func (s strictEqualMatcher) Match(actualValue any) MatchResult {
	isStrictEqual := s.expected == actualValue

	if isStrictEqual {
		return Result.Matching()
	} else {
		return Result.NotMatching(Result.Message(
			"not equal",
			fmt.Sprintf("%T(%+v)", s.expected, s.expected),
			fmt.Sprintf("%T(%+v)", actualValue, actualValue),
		), nil)
	}
}
