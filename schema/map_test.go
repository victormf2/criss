package s

import "testing"

func TestMapSchema(t *testing.T) {
	t.Run("valid map with string keys and int values", func(t *testing.T) {
		value := map[string]any{"a": 1, "b": 2}
		var target map[string]int
		err := Map(String(), Int()).Parse(value, &target)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if len(target) != 2 || target["a"] != 1 || target["b"] != 2 {
			t.Fatalf("expected {a:1, b:2}, got %v", target)
		}
	})

	t.Run("valid map with int keys", func(t *testing.T) {
		value := map[int]any{1: "one", 2: "two"}
		var target map[int]string
		err := Map(Int(), String()).Parse(value, &target)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if len(target) != 2 || target[1] != "one" || target[2] != "two" {
			t.Fatalf("expected {1:one, 2:two}, got %v", target)
		}
	})

	t.Run("min length fails", func(t *testing.T) {
		value := map[string]any{"a": 1}
		var target map[string]int
		err := Map(String(), Int()).Min(2).Parse(value, &target)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if len(err.Issues) != 1 || err.Issues[0].Code != "too_small" {
			t.Fatalf("expected 'too_small' issue, got %v", err.Issues)
		}
	})

	t.Run("max length fails", func(t *testing.T) {
		value := map[string]any{"a": 1, "b": 2, "c": 3}
		var target map[string]int
		err := Map(String(), Int()).Max(2).Parse(value, &target)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if len(err.Issues) != 1 || err.Issues[0].Code != "too_big" {
			t.Fatalf("expected 'too_big' issue, got %v", err.Issues)
		}
	})

	t.Run("value validation error", func(t *testing.T) {
		value := map[string]any{"a": 1, "b": 2, "c": 3}
		var target map[string]int
		err := Map(String(), Int().Min(5)).Parse(value, &target)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if len(err.Issues) != 3 {
			t.Fatalf("expected 3 issues (one per value), got %d: %v", len(err.Issues), err.Issues)
		}
	})

	t.Run("invalid type error", func(t *testing.T) {
		value := "not a map"
		var target map[string]int
		err := Map(String(), Int()).Parse(value, &target)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if len(err.Issues) != 1 || err.Issues[0].Code != "invalid_type" {
			t.Fatalf("expected 'invalid_type' issue, got %v", err.Issues)
		}
	})

	t.Run("empty map valid", func(t *testing.T) {
		value := map[string]any{}
		var target map[string]int
		err := Map(String(), Int()).Parse(value, &target)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if len(target) != 0 {
			t.Fatalf("expected empty map, got %v", target)
		}
	})

	t.Run("nested paths with struct value", func(t *testing.T) {
		type Person struct {
			Name string
			Age  int
		}
		value := map[string]any{
			"alice": Person{Name: "A", Age: 25},
			"bob":   Person{Name: "Bob", Age: 15},
		}
		var target map[string]Person
		schema := Map(String(), Struct{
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
		if !paths["alice.Name"] || !paths["bob.Age"] {
			t.Fatalf("expected paths ['alice.Name', 'bob.Age'], got %v", err.Issues)
		}
	})

	t.Run("immutability", func(t *testing.T) {
		base := Map(String(), Int())
		modified := base.Min(2)
		_ = modified

		value := map[string]any{"a": 1}
		var target1 map[string]int
		var target2 map[string]int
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