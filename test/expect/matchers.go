package expect

import (
	"github.com/victormf2/criss/test/matchers"
)

func Any() matchers.AnyMatcher {
	return matchers.NewAnyMatcher()
}

func AnyOf[T any]() matchers.AnyOfMatcher[T] {
	return matchers.NewAnyOfMatcher[T]()
}

func Bool() matchers.BoolMatcher {
	return matchers.NewBoolMatcher()
}

func DeepEqual(expected any) matchers.DeepEqualMatcher {
	return matchers.NewDeepEqualMatcher(expected)
}

func Float() matchers.FloatMatcher {
	return matchers.NewFloatMatcher()
}

func Int() matchers.IntMatcher {
	return matchers.NewIntMatcher()
}

func Map() matchers.MapMatcher {
	return matchers.NewMapMatcher()
}

func Slice() matchers.SliceMatcher {
	return matchers.NewSliceMatcher()
}

func String() matchers.StringMatcher {
	return matchers.NewStringMatcher()
}

func Struct() matchers.StructMatcher {
	return matchers.NewStructMatcher()
}

func Uint() matchers.UintMatcher {
	return matchers.NewUintMatcher()
}
