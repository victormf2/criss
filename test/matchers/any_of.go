package matchers

import (
	"fmt"
)

type AnyOfMatcher[T any] interface {
	Matcher
}

func NewAnyOfMatcher[T any]() AnyOfMatcher[T] {
	return anyOfMatcher[T]{}
}

type anyOfMatcher[T any] struct{}

func (a anyOfMatcher[T]) String() string {
	var zero T
	return fmt.Sprintf("%T", zero)
}

func (a anyOfMatcher[T]) Match(actualValue any) MatchResult {
	_, isT := actualValue.(T)

	if isT {
		return Result.Matching()
	} else {
		return Result.NotMatching(Result.Message(
			"incorrect type",
			fmt.Sprintf("%T", *new(T)),
			fmt.Sprintf("%T", actualValue),
		), nil)
	}
}
