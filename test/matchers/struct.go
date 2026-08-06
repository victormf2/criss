package matchers

import (
	"fmt"
	"reflect"
	"slices"

	"github.com/victormf2/criss/test/internal/x"
	"github.com/victormf2/criss/test/internal/z"
)

type StructMatcher interface {
	Matcher
}

func NewStructMatcher() StructMatcher {
	return structMatcher{}
}

type structMatcher struct {
	rules []structMatchingRule
}

type structMatchingRule interface {
	fmt.Stringer
	Match(actualStructReflect reflect.Value) MatchResult
}

func (a structMatcher) String() string {
	if len(a.rules) == 0 {
		return "struct"
	}

	if len(a.rules) == 1 {
		structEqual, ok := a.rules[0].(structDeepEqual)
		if ok {
			return structEqual.String()
		}
	}

	return x.Map{
		"struct": x.NewLineIndent(
			"\t", z.StringerList[structMatchingRule](a.rules),
		),
	}.String()
}

func (a structMatcher) withRule(rule structMatchingRule) structMatcher {
	a.rules = append(slices.Clone(a.rules), rule)
	return a
}

// ------
type structDeepEqual struct {
	expectedStructReflect reflect.Value
}

func (s structDeepEqual) String() string {
	return fmt.Sprint(s.expectedStructReflect.Interface())
}

func (s structDeepEqual) Match(actualStructReflect reflect.Value) MatchResult {
	problemsByField := map[any]MatchResult{}
	// Compare field by field
	for i := range s.expectedStructReflect.NumField() {
		expectedField := s.expectedStructReflect.Type().Field(i)

		// Skip private (unexported) fields
		if !expectedField.IsExported() {
			continue
		}
		expectedFieldReflect := s.expectedStructReflect.Field(i)

		// Skip zero values
		if expectedFieldReflect.IsZero() {
			continue
		}

		fieldName := expectedField.Name
		actualFieldReflect := actualStructReflect.FieldByName(fieldName)
		if !actualFieldReflect.IsValid() {
			problemsByField[fieldName] = Result.NotMatching(
				z.StringerValue("field not found"),
				nil,
			)
			continue
		}
		expectedFieldValue := expectedFieldReflect.Interface()
		fieldMatcher, isMatcher := expectedFieldValue.(Matcher)
		if !isMatcher {
			fieldMatcher = NewDeepEqualMatcher(expectedFieldValue)
		}
		actualFieldValue := actualFieldReflect.Interface()
		fieldMatchResult := fieldMatcher.Match(actualFieldValue)
		if !fieldMatchResult.Matches() {
			problemsByField[fieldName] = fieldMatchResult
		}
	}
	if len(problemsByField) == 0 {
		return Result.Matching()
	}

	return Result.NotMatching(z.StringerValue("structs not equal"), problemsByField)
}

func (a structMatcher) DeepEqual(expectedValue any) StructMatcher {
	expectedStructReflect, isStruct := getStruct(expectedValue)
	if !isStruct {
		panic("matching only accepts structs")
	}

	a.rules = []structMatchingRule{
		structDeepEqual{
			expectedStructReflect: expectedStructReflect,
		},
	}
	return a
}

// ------

func (a structMatcher) Match(actualValue any) MatchResult {
	actualStructReflect, isStruct := getStruct(actualValue)
	if !isStruct {
		return Result.NotMatching(
			Result.Message(
				"invalid type",
				"struct",
				fmt.Sprintf("%T(%v)", actualValue, actualValue),
			),
			nil,
		)
	}

	failedMatchResults := []MatchResult{}
	for _, rule := range a.rules {
		matchResult := rule.Match(actualStructReflect)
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
			"invalid struct",
			a.String(),
			x.NewLineIndent(
				"\t", z.StringerList[MatchResult](failedMatchResults),
			).String(),
		),
		nil,
	)

}

func getStruct(value any) (reflect.Value, bool) {
	structValue := reflect.ValueOf(value)
	if structValue.Kind() == reflect.Pointer {
		structValue = structValue.Elem()
	}

	if structValue.Kind() == reflect.Struct {
		return structValue, true
	}

	return reflect.Value{}, false
}
