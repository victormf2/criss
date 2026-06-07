package s

type IntSchema struct {
	min *int
	max *int
}

func Int() IntSchema {
	return IntSchema{}
}

func (s IntSchema) Min(n int) IntSchema {
	s.min = &n
	return s
}

func (s IntSchema) Max(n int) IntSchema {
	s.max = &n
	return s
}

func (s IntSchema) Parse(value any, target any) *ParseError {
	num, ok := value.(int)
	if !ok {
		return &ParseError{
			Message: "validation failed",
			Issues: []ParseIssue{
				{Message: "expected int", Code: "invalid_type"},
			},
		}
	}

	var issues []ParseIssue

	if s.min != nil && num < *s.min {
		issues = append(issues, ParseIssue{
			Message: "number must be greater than or equal to minimum",
			Code:    "too_small",
		})
	}

	if s.max != nil && num > *s.max {
		issues = append(issues, ParseIssue{
			Message: "number must be less than or equal to maximum",
			Code:    "too_big",
		})
	}

	if len(issues) > 0 {
		return &ParseError{
			Message: "validation failed",
			Issues:  issues,
		}
	}

	t, ok := target.(*int)
	if !ok {
		panic("IntSchema.Parse: target must be *int")
	}
	*t = num
	return nil
}
