package s

type FloatSchema struct {
	min *float64
	max *float64
}

func Float() FloatSchema {
	return FloatSchema{}
}

func (s FloatSchema) Min(n float64) FloatSchema {
	s.min = &n
	return s
}

func (s FloatSchema) Max(n float64) FloatSchema {
	s.max = &n
	return s
}

func (s FloatSchema) Parse(value any, target any) *ParseError {
	num, ok := value.(float64)
	if !ok {
		return &ParseError{
			Message: "validation failed",
			Issues: []ParseIssue{
				{Message: "expected float64", Code: "invalid_type"},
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

	t, ok := target.(*float64)
	if !ok {
		panic("FloatSchema.Parse: target must be *float64")
	}
	*t = num
	return nil
}