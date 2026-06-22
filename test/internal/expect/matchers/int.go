package matchers

import (
	"fmt"
	"reflect"

	"github.com/victormf2/criss/test/internal/expect"
)

func NewIntMatcher() expect.IntMatcher {
	return &intMatcher{}
}

type intMatcher struct {
	min *int64
	max *int64
}

func (a *intMatcher) clone() *intMatcher {
	newMatcher := &intMatcher{
		min: a.min,
		max: a.max,
	}
	return newMatcher
}

func (a *intMatcher) LessThan(value int64) expect.IntMatcher {
	newMatcher := a.clone()
	newMatcher.max = new(value - 1)
	return newMatcher
}

func (a *intMatcher) LessThanOrEqualTo(value int64) expect.IntMatcher {
	newMatcher := a.clone()
	newMatcher.max = new(value)
	return newMatcher
}

func (a *intMatcher) GreaterThan(value int64) expect.IntMatcher {
	newMatcher := a.clone()
	newMatcher.min = new(value + 1)
	return newMatcher
}

func (a *intMatcher) GreaterThanOrEqualTo(value int64) expect.IntMatcher {
	newMatcher := a.clone()
	newMatcher.min = new(value)
	return newMatcher
}

func (a *intMatcher) Match(actualValue any) expect.MatchResult {
	actualValueInt, ok := getInt(actualValue)
	if !ok {
		return expect.DoesNotMatch(fmt.Sprintf("Expected type int, int8, int16, int32 or int64, but got %T", actualValue), nil)
	}

	if a.min != nil && actualValueInt < *a.min {
		return expect.DoesNotMatch(fmt.Sprintf("Expected int >= %d, but got %d", *a.min, actualValueInt), nil)
	}

	if a.max != nil && actualValueInt > *a.max {
		return expect.DoesNotMatch(fmt.Sprintf("Expected int <= %d, but got %d", *a.max, actualValueInt), nil)
	}

	return expect.Matches()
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
