package s

type BoolSchema struct{}

func Bool() BoolSchema {
	return BoolSchema{}
}

func (s BoolSchema) Parse(value any, target any) *ParseError {
	b, ok := value.(bool)
	if !ok {
		return &ParseError{
			Message: "validation failed",
			Issues: []ParseIssue{
				{Message: "expected bool", Code: "invalid_type"},
			},
		}
	}

	t, ok := target.(*bool)
	if !ok {
		panic("BoolSchema.Parse: target must be *bool")
	}
	*t = b
	return nil
}