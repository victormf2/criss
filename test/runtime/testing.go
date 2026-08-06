package runtime

import "context"

type TestingT interface {
	Fatalf(format string, args ...any)
	Fatal(args ...any)
	Helper()
}

type TestingTWithContext interface {
	Context() context.Context
}

func As[T any](value any) T {
	if value == nil {
		var zero T
		return zero
	}
	return value.(T)
}

type MockT struct {
	Failed bool
}

func (m *MockT) Fatalf(format string, args ...any) {
	m.Failed = true
}
func (m *MockT) Fatal(args ...any) {
	m.Failed = true
}
func (m *MockT) Helper() {}
