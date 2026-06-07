package s

type ISchema interface {
	Parse(value any, target any) *ParseError
}

type ParseError struct {
	Message string
	Issues  []ParseIssue
}

type ParseIssue struct {
	Path    []string
	Message string
	Code    string
}

func (e *ParseError) Error() string {
	return e.Message
}
