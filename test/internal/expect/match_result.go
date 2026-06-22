package expect

import (
	"fmt"
	"maps"
	"strings"
)

func Matches() *matchResult {
	return &matchResult{matches: true}
}

func DoesNotMatch(message string, problemsByField map[any]MatchResult) *matchResult {
	return &matchResult{matches: false, message: message, problemsByField: problemsByField}
}

type matchResult struct {
	matches         bool
	message         string
	problemsByField map[any]MatchResult
}

func (r *matchResult) Matches() bool {
	return r.matches
}

func (r *matchResult) ProblemsByField() map[any]MatchResult {
	return maps.Clone(r.problemsByField)
}

func (r *matchResult) String() string {
	if len(r.problemsByField) == 0 {
		return r.message
	}

	messages := r.fieldsMessages("")
	messagesStr := []string{}
	for _, message := range messages {
		messagesStr = append(messagesStr, message.String())
	}
	return fmt.Sprintf("\n%s:\n%s", r.message, strings.Join(messagesStr, "\n"))
}

type matchResultMessage struct {
	Key     string
	Message string
}

func (m matchResultMessage) String() string {
	return fmt.Sprintf("\t%s:\n%s", m.Key, indent(m.Message, "\t\t"))
}

func indent(s string, prefix string) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		if line != "" {
			lines[i] = prefix + line
		}
	}
	return strings.Join(lines, "\n")
}

func (r *matchResult) fieldsMessages(parentKey string) []matchResultMessage {
	if len(r.problemsByField) == 0 {
		return []matchResultMessage{
			{Key: parentKey, Message: r.message},
		}
	}

	allFieldsMessages := []matchResultMessage{}
	for key, fieldMatchResult := range r.problemsByField {
		internalMatchResult, ok := fieldMatchResult.(*matchResult)
		if !ok {
			allFieldsMessages = append(allFieldsMessages, matchResultMessage{
				Key:     pushKey(parentKey, key),
				Message: fieldMatchResult.String(),
			})
			continue
		}
		fieldMessages := internalMatchResult.fieldsMessages(pushKey(parentKey, key))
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
