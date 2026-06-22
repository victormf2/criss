package expectations

import (
	"reflect"

	"github.com/victormf2/criss/test/internal"
	"github.com/victormf2/criss/test/internal/expect/matchers"
)

func (e *expector) ToContainAny(t internal.TestingT, expected ...any) {
	actual := e.value

	reflectActual := reflect.ValueOf(actual)
	if reflectActual.Kind() == reflect.Pointer {
		reflectActual = reflectActual.Elem()
	}

	switch reflectActual.Kind() {
	case reflect.String:
		matchResult := matchers.NewStringMatcher().ContainingAny(expected...).Match(actual)
		if !matchResult.Matches() {
			t.Fatalf(matchResult.String())
		}
	case reflect.Array:
		fallthrough
	case reflect.Slice:
		matchResult := matchers.NewSliceMatcher().ContainingAny(expected...).Match(actual)
		if !matchResult.Matches() {
			t.Fatalf(matchResult.String())
		}
	case reflect.Map:
		keyValues := [][2]any{}
		for _, e := range expected {
			kv, ok := e.([2]any)
			if !ok {
				t.Fatalf("expected values should be key value pairs ([2]any) for maps")
			}
			keyValues = append(keyValues, kv)
		}
		matchResult := matchers.NewMapMatcher().ContainingAny(keyValues...).Match(actual)
		if !matchResult.Matches() {
			t.Fatalf(matchResult.String())
		}
	default:
		t.Fatalf("ToContainAny should be called only for arrays, maps, strings, slices or pointers to any of those types")
	}
}

func (e *expector) ToContainAll(t internal.TestingT, expected ...any) {
	actual := e.value

	reflectActual := reflect.ValueOf(actual)
	if reflectActual.Kind() == reflect.Pointer {
		reflectActual = reflectActual.Elem()
	}

	switch reflectActual.Kind() {
	case reflect.String:
		matchResult := matchers.NewStringMatcher().ContainingAll(expected...).Match(actual)
		if !matchResult.Matches() {
			t.Fatalf(matchResult.String())
		}
	case reflect.Array:
		fallthrough
	case reflect.Slice:
		matchResult := matchers.NewSliceMatcher().ContainingAll(expected...).Match(actual)
		if !matchResult.Matches() {
			t.Fatalf(matchResult.String())
		}
	case reflect.Map:
		keyValues := [][2]any{}
		for _, e := range expected {
			kv, ok := e.([2]any)
			if !ok {
				t.Fatalf("expected values should be key value pairs ([2]any) for maps")
			}
			keyValues = append(keyValues, kv)
		}
		matchResult := matchers.NewMapMatcher().ContainingAll(keyValues...).Match(actual)
		if !matchResult.Matches() {
			t.Fatalf(matchResult.String())
		}
	default:
		t.Fatalf("ToContainAll should be called only for arrays, maps, strings, slices or pointers to any of those types")
	}
}
