package matchers

import (
	"fmt"
	"maps"

	"github.com/victormf2/criss/test/internal/x"
	"github.com/victormf2/criss/test/internal/z"
)

var Result = result{
	Matching: func() MatchResult {
		return matchResult_Matching{}
	},
	NotMatching: func(message fmt.Stringer, problemsByField map[any]MatchResult) MatchResult {
		return matchResult_NotMatching{
			message:         message,
			problemsByField: problemsByField,
		}
	},
	Message: func(source, expected, actual string) fmt.Stringer {
		return matchResultMessage{
			short:    source,
			expected: expected,
			actual:   actual,
		}
	},
}

type result struct {
	// Creates a Matching MatchResult:
	//   - Matches: returns true
	//   - ProblemsByField: returns empty map
	//   - String: returns empty string
	Matching func() MatchResult
	// Creates a NotMatching MatchResult:
	//   - Matches: returns false
	//   - ProblemsByField: returns a clone of the problemsByField provided in the parameters
	//   - String: returns the message with a list of problemsByField
	NotMatching func(message fmt.Stringer, problemsByField map[any]MatchResult) MatchResult
	// Creates
	Message func(short string, expected string, actual string) fmt.Stringer
}

type MatchResult interface {
	fmt.Stringer
	Matches() bool
	ProblemsByField() map[any]MatchResult
}

type MatchResultWithMessagesByField interface {
	FieldMessages(parentKey string) []fmt.Stringer
}

type matchResult_Matching struct {
}

func (m matchResult_Matching) Matches() bool {
	return true
}

func (m matchResult_Matching) ProblemsByField() map[any]MatchResult {
	return map[any]MatchResult{}
}

func (m matchResult_Matching) String() string {
	return ""
}

type matchResult_NotMatching struct {
	message         fmt.Stringer
	problemsByField map[any]MatchResult
}

func (m matchResult_NotMatching) Matches() bool {
	return false
}

func (m matchResult_NotMatching) ProblemsByField() map[any]MatchResult {
	return maps.Clone(m.problemsByField)
}

func (m matchResult_NotMatching) String() string {
	if len(m.problemsByField) == 0 {
		return m.message.String()
	}

	fieldMessages := m.FieldMessages("")
	return x.Map{
		m.message: x.NewLineIndent("\t", fieldMessages),
	}.String()
}

// FieldMessages implements [MatchResultWithMessagesByField].
//
// If [matchResult_NotMatching.ProblemsByField] is empty, then
func (m matchResult_NotMatching) FieldMessages(parentKey string) []fmt.Stringer {
	if len(m.problemsByField) == 0 {
		return nil
	}

	allFieldsMessages := []fmt.Stringer{}
	for key, fieldMatchResult := range m.problemsByField {
		fieldMatchResultWithMessagesByField, hasMessagesByField := fieldMatchResult.(MatchResultWithMessagesByField)
		if !hasMessagesByField {
			allFieldsMessages = append(allFieldsMessages, x.Map{
				pushKey(parentKey, key): x.NewLineIndent(
					"\t", fieldMatchResult,
				),
			})
			continue
		}
		fieldMessages := fieldMatchResultWithMessagesByField.FieldMessages(pushKey(parentKey, key))
		allFieldsMessages = append(allFieldsMessages, fieldMessages...)
	}

	return allFieldsMessages
}

func pushKey(parentKey string, key any) string {
	intKey, isInt := key.(int)
	if isInt {
		return fmt.Sprintf("%s[%v]", parentKey, intKey)
	}
	return fmt.Sprintf("%s.%v", parentKey, key)
}

type matchResultMessage struct {
	short    string
	expected string
	actual   string
}

func (m matchResultMessage) String() string {
	return z.StringerKv{
		z.StringerValue(m.short),
		z.StringerNewLineIndent("\t", z.StringerMap{
			z.StringerValue("Expected"): z.StringerValue(m.expected),
			z.StringerValue("Received"): z.StringerValue(m.actual),
		}),
	}.String()
}

// Type assertions
var _ MatchResult = matchResult_Matching{}
var _ MatchResult = matchResult_NotMatching{}
var _ MatchResultWithMessagesByField = matchResult_NotMatching{}
