package matchers

import (
	"fmt"
	"reflect"

	"github.com/victormf2/criss/test/internal/expect"
)

func NewStructMatcher() expect.StructMatcher {
	return &structMatcher{}
}

type structMatcher struct {
	expectedReflectValue reflect.Value
}

func (a *structMatcher) clone() *structMatcher {
	newMatcher := &structMatcher{
		expectedReflectValue: a.expectedReflectValue,
	}

	return newMatcher
}

func (a *structMatcher) matching(value any) expect.StructMatcher {
	structReflectValue, ok := getStructValue(value)
	if !ok {
		panic("matching only accepts structs")
	}

	newMatcher := a.clone()
	newMatcher.expectedReflectValue = structReflectValue
	return newMatcher
}

func (a *structMatcher) Match(value any) expect.MatchResult {
	actualReflectValue, ok := getStructValue(value)
	if !ok {
		return expect.DoesNotMatch(fmt.Sprintf("Expected type struct, but got %T", value), nil)
	}

	problemsByField := map[any]expect.MatchResult{}
	// Compare field by field
	for i := range a.expectedReflectValue.NumField() {
		expectedField := a.expectedReflectValue.Type().Field(i)

		// Skip private (unexported) fields
		if !expectedField.IsExported() {
			continue
		}
		expectedFieldReflectValue := a.expectedReflectValue.Field(i)

		// Skip zero values in expected
		if expectedFieldReflectValue.IsZero() {
			continue
		}

		fieldName := expectedField.Name
		actualFieldReflectValue := actualReflectValue.FieldByName(fieldName)
		if !actualFieldReflectValue.IsValid() {
			problemsByField[fieldName] = expect.DoesNotMatch("field does not exist in actual value", nil)
			continue
		}
		expectedFieldValue := expectedFieldReflectValue.Interface()
		fieldMatcher, isMatcher := expectedFieldValue.(expect.Matcher)
		if !isMatcher {
			fieldMatcher = NewGeneralMatcher(expectedFieldValue)
		}
		actualFieldValue := actualFieldReflectValue.Interface()
		fieldMatchResult := fieldMatcher.Match(actualFieldValue)
		if !fieldMatchResult.Matches() {
			problemsByField[fieldName] = fieldMatchResult
		}
	}
	if len(problemsByField) > 0 {
		return expect.DoesNotMatch("struct does not match", problemsByField)
	}
	return expect.Matches()

}

func getStructValue(value any) (reflect.Value, bool) {
	structValue := reflect.ValueOf(value)
	if structValue.Kind() == reflect.Pointer {
		structValue = structValue.Elem()
	}

	if structValue.Kind() == reflect.Struct {
		return structValue, true
	}

	return reflect.Value{}, false
}
