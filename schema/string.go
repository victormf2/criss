package s

import (
	"net/mail"
)

type StringSchema struct {
	min   *int
	max   *int
	email bool
}

func String() StringSchema {
	return StringSchema{}
}

func (s StringSchema) Min(n int) StringSchema {
	s.min = &n
	return s
}

func (s StringSchema) Max(n int) StringSchema {
	s.max = &n
	return s
}

func (s StringSchema) Email() StringSchema {
	s.email = true
	return s
}

func (s StringSchema) Parse(value any, target any) *ParseError {
	str, ok := value.(string)
	if !ok {
		return &ParseError{
			Message: "validation failed",
			Issues: []ParseIssue{
				{Message: "expected string", Code: "invalid_type"},
			},
		}
	}

	var issues []ParseIssue

	if s.min != nil && len(str) < *s.min {
		issues = append(issues, ParseIssue{
			Message: "string must contain at least the minimum number of characters",
			Code:    "too_small",
		})
	}

	if s.max != nil && len(str) > *s.max {
		issues = append(issues, ParseIssue{
			Message: "string must contain at most the maximum number of characters",
			Code:    "too_big",
		})
	}

	if s.email {
		if _, err := mail.ParseAddress(str); err != nil {
			issues = append(issues, ParseIssue{
				Message: "invalid email",
				Code:    "invalid_email",
			})
		}
	}

	if len(issues) > 0 {
		return &ParseError{
			Message: "validation failed",
			Issues:  issues,
		}
	}

	t, ok := target.(*string)
	if !ok {
		panic("StringSchema.Parse: target must be *string")
	}
	*t = str
	return nil
}
