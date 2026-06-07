package s

import (
	"fmt"
	"reflect"
)

type MapSchema struct {
	keySchema   ISchema
	valueSchema ISchema
	minLen      *int
	maxLen      *int
}

func Map(key ISchema, value ISchema) MapSchema {
	return MapSchema{
		keySchema:   key,
		valueSchema: value,
	}
}

func (m MapSchema) Min(n int) MapSchema {
	m.minLen = &n
	return m
}

func (m MapSchema) Max(n int) MapSchema {
	m.maxLen = &n
	return m
}

func (m MapSchema) Parse(value any, target any) *ParseError {
	valueVal := reflect.ValueOf(value)
	if valueVal.Kind() != reflect.Map {
		return &ParseError{
			Message: "validation failed",
			Issues: []ParseIssue{
				{Message: "expected map", Code: "invalid_type"},
			},
		}
	}

	length := valueVal.Len()
	if m.minLen != nil && length < *m.minLen {
		return &ParseError{
			Message: "validation failed",
			Issues: []ParseIssue{
				{Message: "map length must be at least minimum", Code: "too_small"},
			},
		}
	}
	if m.maxLen != nil && length > *m.maxLen {
		return &ParseError{
			Message: "validation failed",
			Issues: []ParseIssue{
				{Message: "map length must be at most maximum", Code: "too_big"},
			},
		}
	}

	targetVal := reflect.ValueOf(target)
	if targetVal.Kind() != reflect.Ptr || targetVal.Elem().Kind() != reflect.Map {
		panic("MapSchema.Parse: target must be a pointer to a map")
	}

	targetType := targetVal.Elem().Type()
	newMap := reflect.MakeMap(targetType)

	var allIssues []ParseIssue

	iter := valueVal.MapRange()
	for iter.Next() {
		k := iter.Key()
		v := iter.Value()

		keyElem := reflect.New(targetType.Key())
		if parseErr := m.keySchema.Parse(k.Interface(), keyElem.Interface()); parseErr != nil {
			for _, issue := range parseErr.Issues {
				issue.Path = append([]string{"key"}, issue.Path...)
				allIssues = append(allIssues, issue)
			}
			continue
		}

		valElem := reflect.New(targetType.Elem())
		if parseErr := m.valueSchema.Parse(v.Interface(), valElem.Interface()); parseErr != nil {
			for _, issue := range parseErr.Issues {
				issue.Path = append([]string{anyToStr(k)}, issue.Path...)
				allIssues = append(allIssues, issue)
			}
			continue
		}

		newMap.SetMapIndex(keyElem.Elem(), valElem.Elem())
	}

	if len(allIssues) > 0 {
		return &ParseError{
			Message: "validation failed",
			Issues:  allIssues,
		}
	}

	targetVal.Elem().Set(newMap)
	return nil
}

func anyToStr(v reflect.Value) string {
	return fmt.Sprintf("%v", v.Interface())
}
