package s

import "testing"

type Address struct {
	Street string
	City   string
}

type CreateUserInput struct {
	Name    string
	Age     int
	Address Address
}

var CreateUserInputSchema = Struct{
	"Name": String().Min(2),
	"Age":  Int().Min(18),
	"Address": Struct{
		"Street": String().Min(2),
		"City":   String().Min(2),
	},
}

func TestStruct(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		input := CreateUserInput{
			Name: "Alice",
			Age:  25,
			Address: Address{
				Street: "Main St",
				City:   "Springfield",
			},
		}
		var result CreateUserInput
		err := CreateUserInputSchema.Parse(input, &result)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if result.Name != "Alice" {
			t.Fatalf("expected Name 'Alice', got %q", result.Name)
		}
		if result.Age != 25 {
			t.Fatalf("expected Age 25, got %d", result.Age)
		}
		if result.Address.Street != "Main St" {
			t.Fatalf("expected Street 'Main St', got %q", result.Address.Street)
		}
		if result.Address.City != "Springfield" {
			t.Fatalf("expected City 'Springfield', got %q", result.Address.City)
		}
	})

	t.Run("accepts pointer value", func(t *testing.T) {
		input := &CreateUserInput{
			Name: "Alice",
			Age:  25,
			Address: Address{
				Street: "Main St",
				City:   "Springfield",
			},
		}
		var result CreateUserInput
		err := CreateUserInputSchema.Parse(input, &result)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if result.Name != "Alice" {
			t.Fatalf("expected Name 'Alice', got %q", result.Name)
		}
	})

	t.Run("multiple nested errors", func(t *testing.T) {
		input := CreateUserInput{
			Name: "A", // too short
			Age:  15,  // too small
			Address: Address{
				Street: "X", // too short
				City:   "Springfield",
			},
		}
		var result CreateUserInput
		err := CreateUserInputSchema.Parse(input, &result)
		if err == nil {
			t.Fatal("expected error, got nil")
		}

		if len(err.Issues) != 3 {
			t.Fatalf("expected 3 issues, got %d: %+v", len(err.Issues), err.Issues)
		}

		paths := map[string]bool{}
		for _, issue := range err.Issues {
			paths[issue.Path[0]] = true
		}
		if !paths["Name"] || !paths["Age"] || !paths["Address"] {
			t.Fatalf("expected issues in Name, Age, and Address, got %+v", err.Issues)
		}
	})

	t.Run("nested path", func(t *testing.T) {
		input := CreateUserInput{
			Name: "Alice",
			Age:  25,
			Address: Address{
				Street: "X", // too short
				City:   "Springfield",
			},
		}
		var result CreateUserInput
		err := CreateUserInputSchema.Parse(input, &result)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if len(err.Issues) != 1 {
			t.Fatalf("expected 1 issue, got %d: %+v", len(err.Issues), err.Issues)
		}
		if len(err.Issues[0].Path) != 2 {
			t.Fatalf("expected nested path of length 2, got %v", err.Issues[0].Path)
		}
		if err.Issues[0].Path[0] != "Address" || err.Issues[0].Path[1] != "Street" {
			t.Fatalf("expected path ['Address','Street'], got %v", err.Issues[0].Path)
		}
	})

	t.Run("missing field in value", func(t *testing.T) {
		type PartialInput struct {
			Name string
			Age  int
		}
		input := PartialInput{
			Name: "Alice",
			Age:  25,
		}
		var result CreateUserInput
		err := CreateUserInputSchema.Parse(input, &result)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		found := false
		for _, issue := range err.Issues {
			if len(issue.Path) == 1 && issue.Path[0] == "Address" && issue.Code == "missing_field" {
				found = true
			}
		}
		if !found {
			t.Fatalf("expected missing_field issue for 'Address', got %+v", err.Issues)
		}
	})

	t.Run("panics on missing field in target", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Fatal("expected panic, got nil")
			}
		}()
		type WrongTarget struct {
			Name string
		}
		schema := Struct{
			"Name": String(),
			"Age":  Int(),
		}
		input := CreateUserInput{Name: "Alice", Age: 25}
		var result WrongTarget
		_ = schema.Parse(input, &result)
	})

	t.Run("panics on non-struct value", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Fatal("expected panic, got nil")
			}
		}()
		input := "not a struct"
		var result CreateUserInput
		_ = CreateUserInputSchema.Parse(input, &result)
	})

	t.Run("panics on non-pointer target", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Fatal("expected panic, got nil")
			}
		}()
		input := CreateUserInput{Name: "Alice", Age: 25}
		var result CreateUserInput
		_ = CreateUserInputSchema.Parse(input, result) // not a pointer
	})
}
