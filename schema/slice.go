package s

import "reflect"

type SliceSchema struct {
	inner  ISchema
	minLen *int
	maxLen *int
}

func Slice(inner ISchema) SliceSchema {
	return SliceSchema{inner: inner}
}

func (s SliceSchema) Min(n int) SliceSchema {
	s.minLen = &n
	return s
}

func (s SliceSchema) Max(n int) SliceSchema {
	s.maxLen = &n
	return s
}

func (s SliceSchema) Parse(value any, target any) *ParseError {
	valueVal := reflect.ValueOf(value)
	if valueVal.Kind() != reflect.Slice {
		return &ParseError{
			Message: "validation failed",
			Issues: []ParseIssue{
				{Message: "expected slice", Code: "invalid_type"},
			},
		}
	}

	length := valueVal.Len()
	if s.minLen != nil && length < *s.minLen {
		return &ParseError{
			Message: "validation failed",
			Issues: []ParseIssue{
				{Message: "slice length must be at least minimum", Code: "too_small"},
			},
		}
	}
	if s.maxLen != nil && length > *s.maxLen {
		return &ParseError{
			Message: "validation failed",
			Issues: []ParseIssue{
				{Message: "slice length must be at most maximum", Code: "too_big"},
			},
		}
	}

	targetVal := reflect.ValueOf(target)
	if targetVal.Kind() != reflect.Ptr || targetVal.Elem().Kind() != reflect.Slice {
		panic("SliceSchema.Parse: target must be a pointer to a slice")
	}

	targetType := targetVal.Elem().Type()
	newSlice := reflect.MakeSlice(targetType, 0, length)

	var allIssues []ParseIssue

	for i := 0; i < length; i++ {
		elem := reflect.New(targetType.Elem())
		parseErr := s.inner.Parse(valueVal.Index(i).Interface(), elem.Interface())
		if parseErr != nil {
			for _, issue := range parseErr.Issues {
				issue.Path = append([]string{intToStr(i)}, issue.Path...)
				allIssues = append(allIssues, issue)
			}
			continue
		}
		newSlice = reflect.Append(newSlice, elem.Elem())
	}

	if len(allIssues) > 0 {
		return &ParseError{
			Message: "validation failed",
			Issues:  allIssues,
		}
	}

	targetVal.Elem().Set(newSlice)
	return nil
}

func intToStr(n int) string {
	if n == 0 {
		return "0"
	}
	negative := false
	if n < 0 {
		negative = true
		n = -n
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	if negative {
		digits = append([]byte{'-'}, digits...)
	}
	return string(digits)
}