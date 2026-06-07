package s

import "testing"

func TestSliceSchema(t *testing.T) {
	t.Run("valid slice of ints from []any", func(t *testing.T) {
		value := []any{1, 2, 3}
		var target []int
		err := Slice(Int()).Parse(value, &target)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if len(target) != 3 || target[0] != 1 || target[1] != 2 || target[2] != 3 {
			t.Fatalf("expected [1,2,3], got %v", target)
		}
	})

	t.Run("valid slice of strings", func(t *testing.T) {
		value := []string{"a", "bb", "ccc"}
		var target []string
		err := Slice(String()).Parse(value, &target)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if len(target) != 3 || target[0] != "a" {
			t.Fatalf("expected [a,bb,ccc], got %v", target)
		}
	})

	t.Run("min length fails", func(t *testing.T) {
		value := []any{1, 2}
		var target []int
		err := Slice(Int()).Min(3).Parse(value, &target)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if len(err.Issues) != 1 || err.Issues[0].Code != "too_small" {
			t.Fatalf("expected 'too_small' issue, got %v", err.Issues)
		}
	})

	t.Run("max length fails", func(t *testing.T) {
		value := []any{1, 2, 3, 4, 5}
		var target []int
		err := Slice(Int()).Max(3).Parse(value, &target)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if len(err.Issues) != 1 || err.Issues[0].Code != "too_big" {
			t.Fatalf("expected 'too_big' issue, got %v", err.Issues)
		}
	})

	t.Run("item validation error", func(t *testing.T) {
		value := []any{1, 2, 3}
		var target []int
		err := Slice(Int().Min(5)).Parse(value, &target)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if len(err.Issues) != 3 {
			t.Fatalf("expected 3 issues (one per item), got %d: %v", len(err.Issues), err.Issues)
		}
	})

	t.Run("invalid type error", func(t *testing.T) {
		value := "not a slice"
		var target []int
		err := Slice(Int()).Parse(value, &target)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if len(err.Issues) != 1 || err.Issues[0].Code != "invalid_type" {
			t.Fatalf("expected 'invalid_type' issue, got %v", err.Issues)
		}
	})

	t.Run("empty slice valid", func(t *testing.T) {
		value := []any{}
		var target []int
		err := Slice(Int()).Parse(value, &target)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if len(target) != 0 {
			t.Fatalf("expected empty slice, got %v", target)
		}
	})

	t.Run("nested paths with struct items", func(t *testing.T) {
		type Item struct {
			Name string
			Age  int
		}
		value := []any{
			Item{Name: "A", Age: 25},
			Item{Name: "Bob", Age: 15},
		}
		var target []Item
		schema := Slice(Struct{
			"Name": String().Min(3),
			"Age":  Int().Min(18),
		})
		err := schema.Parse(value, &target)
		if err == nil {
			t.Fatal("expected error, got nil")
		}

		paths := map[string]bool{}
		for _, issue := range err.Issues {
			key := ""
			for _, p := range issue.Path {
				if key == "" {
					key = p
				} else {
					key += "." + p
				}
			}
			paths[key] = true
		}
		if !paths["0.Name"] || !paths["1.Age"] {
			t.Fatalf("expected paths ['0.Name', '1.Age'], got %v", err.Issues)
		}
	})

	t.Run("immutability", func(t *testing.T) {
		base := Slice(Int())
		modified := base.Min(2)
		_ = modified

		value := []any{1}
		var target1 []int
		var target2 []int
		err1 := base.Parse(value, &target1)
		err2 := modified.Parse(value, &target2)
		if err1 != nil {
			t.Fatalf("base schema should not have min constraint")
		}
		if err2 == nil {
			t.Fatalf("modified schema should have min constraint")
		}
	})
}