package matchers_test

import (
	"testing"

	"github.com/victormf2/criss/schema"
	"github.com/victormf2/criss/test/internal/expect/matchers"
)

func TestSchemaMatcher(t *testing.T) {
	t.Run("valid string passes", func(t *testing.T) {
		matcher := matchers.NewSchemaMatcher(schema.String().Min(2))
		result := matcher.Match("hello")
		if !result.Matches() {
			t.Errorf("Expected match to pass, got: %s", result.String())
		}
	})

	t.Run("invalid string fails", func(t *testing.T) {
		matcher := matchers.NewSchemaMatcher(schema.String().Min(5))
		result := matcher.Match("hi")
		if result.Matches() {
			t.Errorf("Expected match to fail, but it passed")
		}
	})

	t.Run("valid int passes", func(t *testing.T) {
		matcher := matchers.NewSchemaMatcher(schema.Int().Min(18))
		result := matcher.Match(25)
		if !result.Matches() {
			t.Errorf("Expected match to pass, got: %s", result.String())
		}
	})

	t.Run("invalid int fails", func(t *testing.T) {
		matcher := matchers.NewSchemaMatcher(schema.Int().Min(18))
		result := matcher.Match(15)
		if result.Matches() {
			t.Errorf("Expected match to fail, but it passed")
		}
	})

	t.Run("struct validation passes", func(t *testing.T) {
		type Address struct {
			Street string
			City   string
		}
		type User struct {
			Name    string
			Age     int
			Address Address
		}

		userSchema := schema.Struct{
			"Name":    schema.String().Min(2),
			"Age":     schema.Int().Min(18),
			"Address": schema.Struct{
				"Street": schema.String().Min(2),
				"City":   schema.String().Min(2),
			},
		}

		matcher := matchers.NewSchemaMatcher(userSchema)
		user := User{
			Name: "Alice",
			Age:  25,
			Address: Address{
				Street: "Main St",
				City:   "Springfield",
			},
		}
		result := matcher.Match(user)
		if !result.Matches() {
			t.Errorf("Expected match to pass, got: %s", result.String())
		}
	})

	t.Run("struct validation fails with nested errors", func(t *testing.T) {
		type Address struct {
			Street string
			City   string
		}
		type User struct {
			Name    string
			Age     int
			Address Address
		}

		userSchema := schema.Struct{
			"Name":    schema.String().Min(2),
			"Age":     schema.Int().Min(18),
			"Address": schema.Struct{
				"Street": schema.String().Min(2),
				"City":   schema.String().Min(2),
			},
		}

		matcher := matchers.NewSchemaMatcher(userSchema)
		user := User{
			Name: "A", // too short
			Age:  15, // too small
			Address: Address{
				Street: "X", // too short
				City:   "Springfield",
			},
		}
		result := matcher.Match(user)
		if result.Matches() {
			t.Errorf("Expected match to fail, but it passed")
		}
	})

	t.Run("slice validation passes", func(t *testing.T) {
		sliceSchema := schema.Slice(schema.Int().Min(1)).Min(2)
		matcher := matchers.NewSchemaMatcher(sliceSchema)
		result := matcher.Match([]int{1, 2, 3})
		if !result.Matches() {
			t.Errorf("Expected match to pass, got: %s", result.String())
		}
	})

	t.Run("slice validation fails on element", func(t *testing.T) {
		sliceSchema := schema.Slice(schema.Int().Min(1)).Min(2)
		matcher := matchers.NewSchemaMatcher(sliceSchema)
		result := matcher.Match([]int{1, 0, 3}) // 0 is invalid
		if result.Matches() {
			t.Errorf("Expected match to fail, but it passed")
		}
	})

	t.Run("slice validation fails on length", func(t *testing.T) {
		sliceSchema := schema.Slice(schema.Int().Min(1)).Min(3)
		matcher := matchers.NewSchemaMatcher(sliceSchema)
		result := matcher.Match([]int{1, 2}) // too short
		if result.Matches() {
			t.Errorf("Expected match to fail, but it passed")
		}
	})

	t.Run("wrong type fails", func(t *testing.T) {
		matcher := matchers.NewSchemaMatcher(schema.String())
		result := matcher.Match(42)
		if result.Matches() {
			t.Errorf("Expected match to fail, but it passed")
		}
	})

	t.Run("nil value fails", func(t *testing.T) {
		matcher := matchers.NewSchemaMatcher(schema.String())
		result := matcher.Match(nil)
		if result.Matches() {
			t.Errorf("Expected match to fail, but it passed")
		}
	})
}