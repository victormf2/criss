package z

import (
	"fmt"
	"iter"
	"reflect"
	"slices"
	"strings"
)

func StringerJoin(separator string, list []fmt.Stringer) fmt.Stringer {
	return StringerFunc(func() string {
		listStr := Map(list, func(_ int, stringer fmt.Stringer) string {
			return stringer.String()
		})
		return strings.Join(listStr, separator)
	})
}

func StringerNewLineIndent(prefix string, next fmt.Stringer) fmt.Stringer {
	return StringerFunc(func() string {
		return "\n" + Indent(prefix, next.String())
	})
}

type StringerValue string

func (s StringerValue) String() string {
	return string(s)
}

const StringerEmpty = StringerValue("")

type StringerFunc func() string

func (s StringerFunc) String() string {
	return s()
}

type StringerList[TStringer fmt.Stringer] []TStringer

func (s StringerList[TStringer]) String() string {
	itemsExpansions := []string{}
	for _, listItem := range s {
		itemExpansion := fmt.Sprintf("- %v", listItem)
		itemsExpansions = append(itemsExpansions, itemExpansion)
	}
	return strings.Join(itemsExpansions, "\n")
}

type StringerKv [2]fmt.Stringer

func (s StringerKv) String() string {
	return fmt.Sprintf("%v: %v", s[0], s[1])
}

type StringerMap map[fmt.Stringer]fmt.Stringer

func (s StringerMap) String() string {
	kvExpansions := []string{}
	for key, value := range s {
		kvExpansion := StringerKv{key, value}.String()
		kvExpansions = append(kvExpansions, kvExpansion)
	}
	return strings.Join(kvExpansions, "\n")
}

func StringerConcat(stringers ...fmt.Stringer) fmt.Stringer {
	return StringerFunc(func() string {
		var result strings.Builder
		for _, v := range stringers {
			result.WriteString(v.String())
		}
		return result.String()
	})
}

func Includes[T any](TSlice []T, predicate func(value T) bool) (int, bool) {
	for i, value := range TSlice {
		if predicate(value) {
			return i, true
		}
	}
	return -1, false
}

// O(N x M), but good if match is expected on first values of TSlice.
func IncludesAnyOf[T any](TSlice []T, firstExampleValue T, otherExampleValues ...T) (int, bool) {
	exampleValues := Prepend(firstExampleValue, slices.All(otherExampleValues))

	for i, actualValue := range TSlice {
		actualValueType := reflect.TypeOf(actualValue)
		for _, exampleValue := range exampleValues {
			exampleValueType := reflect.TypeOf(exampleValue)

			if actualValueType.AssignableTo(exampleValueType) {
				return i, true
			}
		}
	}

	return -1, false
}

func Prepend[T any](value T, rest iter.Seq2[int, T]) iter.Seq2[int, T] {
	return func(yield func(int, T) bool) {
		if !yield(0, value) {
			return
		}
		for i, v := range rest {
			if !yield(i+1, v) {
				return
			}
		}
	}
}

func MapSeq[TIn any, TOut any](TSeq iter.Seq[TIn], mapFn func(value TIn) TOut) iter.Seq[TOut] {
	return func(yield func(TOut) bool) {
		for value := range TSeq {
			if !yield(mapFn(value)) {
				return
			}
		}
	}
}

func MapAs[TIn any, TOut any](TSlice []TIn) []TOut {
	return Map(TSlice, func(i int, in TIn) TOut {
		inAny := any(in)
		return inAny.(TOut)
	})
}

func Indent(prefix string, s string) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		if line != "" {
			lines[i] = prefix + line
		}
	}
	return strings.Join(lines, "\n")
}

func StringerIndent(prefix string, s fmt.Stringer) fmt.Stringer {
	return StringerJoin("\n",
		StringerPrefix(prefix, StringerSplit("\n", s)),
	)
}

func StringerSplit(separator string, s fmt.Stringer) []fmt.Stringer {
	lines := strings.Split(s.String(), separator)
	splits := make([]fmt.Stringer, len(lines))
	for i, line := range lines {
		splits[i] = StringerValue(line)
	}
	return splits
}

func StringerPrefix(prefix string, stringers []fmt.Stringer) []fmt.Stringer {
	prefixStringers := make([]fmt.Stringer, len(stringers))
	for i, stringer := range stringers {
		prefixStringers[i] = StringerValue(prefix + stringer.String())
	}
	return prefixStringers
}
