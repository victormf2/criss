package matchers

import (
	"reflect"

	s "github.com/victormf2/criss/schema"
	"github.com/victormf2/criss/test/internal/expect"
)

func NewSchemaMatcher(schema s.ISchema) expect.SchemaMatcher {
	return &schemaMatcher{schema: schema}
}

type schemaMatcher struct {
	schema s.ISchema
}

func (m *schemaMatcher) Match(value any) expect.MatchResult {
	valueType := reflect.TypeOf(value)
	if valueType == nil {
		return expect.DoesNotMatch("cannot validate nil value", nil)
	}

	target := reflect.New(valueType).Interface()
	parseErr := m.schema.Parse(value, target)

	if parseErr == nil {
		return expect.Matches()
	}

	return expect.DoesNotMatch(parseErr.Message, nil)
}