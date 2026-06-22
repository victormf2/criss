package matchers

import (
	"fmt"
	"reflect"

	"github.com/victormf2/criss/test/internal/expect"
)

func NewUintMatcher() expect.UintMatcher {
	return &uintMatcher{}
}

type uintMatcher struct {
	min *uint64
	max *uint64
}

func (a *uintMatcher) clone() *uintMatcher {
	newMatcher := &uintMatcher{
		min: a.min,
		max: a.max,
	}
	return newMatcher
}

func (a *uintMatcher) LessThan(value uint64) expect.UintMatcher {
	newMatcher := a.clone()
	newMatcher.max = new(value - 1)
	return newMatcher
}

func (a *uintMatcher) LessThanOrEqualTo(value uint64) expect.UintMatcher {
	newMatcher := a.clone()
	newMatcher.max = new(value)
	return newMatcher
}

func (a *uintMatcher) GreaterThan(value uint64) expect.UintMatcher {
	newMatcher := a.clone()
	newMatcher.min = new(value + 1)
	return newMatcher
}

func (a *uintMatcher) GreaterThanOrEqualTo(value uint64) expect.UintMatcher {
	newMatcher := a.clone()
	newMatcher.min = new(value)
	return newMatcher
}

func (a *uintMatcher) Match(value any) expect.MatchResult {
	uintValue, ok := getUint(value)
	if !ok {
		return expect.DoesNotMatch(fmt.Sprintf("Expected type uint, uint8, uint16, uint32 or uint64, but got %T", value), nil)
	}
	if a.min != nil && uintValue < *a.min {
		return expect.DoesNotMatch(fmt.Sprintf("Expected uint >= %d, but got %d", *a.min, uintValue), nil)
	}
	if a.max != nil && uintValue > *a.max {
		return expect.DoesNotMatch(fmt.Sprintf("Expected uint <= %d, but got %d", *a.max, uintValue), nil)
	}
	return expect.Matches()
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
