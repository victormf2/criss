package s

import "testing"

func TestOptionalSchema(t *testing.T) {
	tests := []struct {
		name    string
		schema  OptionalSchema
		value   any
		want    *string
		wantErr bool
	}{
		{
			name:    "nil value returns nil target",
			schema:  Optional(String()),
			value:   nil,
			want:    nil,
			wantErr: false,
		},
		{
			name:    "string value sets target",
			schema:  Optional(String()),
			value:   "hello",
			want:    new("hello"),
			wantErr: false,
		},
		{
			name:    "pointer value dereferences and sets target",
			schema:  Optional(String()),
			value:   new("hello"),
			want:    new("hello"),
			wantErr: false,
		},
		{
			name:    "nil pointer value returns nil target",
			schema:  Optional(String()),
			value:   (*string)(nil),
			want:    nil,
			wantErr: false,
		},
		{
			name:    "invalid value returns error",
			schema:  Optional(String()),
			value:   42,
			want:    nil,
			wantErr: true,
		},
		{
			name:    "inner validation failure",
			schema:  Optional(String().Min(3)),
			value:   "ab",
			want:    nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got *string
			err := tt.schema.Parse(tt.value, &got)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if tt.want == nil && got != nil {
				t.Fatalf("expected nil, got %v", *got)
			}
			if tt.want != nil && got == nil {
				t.Fatal("expected non-nil target, got nil")
			}
			if tt.want != nil && *got != *tt.want {
				t.Fatalf("expected %q, got %q", *tt.want, *got)
			}
		})
	}
}

func TestOptionalSchemaWithStruct(t *testing.T) {
	type User struct {
		Name  string
		Email *string
	}

	schema := Struct{
		"Name":  String().Min(2),
		"Email": Optional(String().Email()),
	}

	t.Run("optional field present", func(t *testing.T) {
		value := struct {
			Name  string
			Email *string
		}{Name: "Alice", Email: new("alice@example.com")}

		var result User
		err := schema.Parse(value, &result)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if result.Email == nil || *result.Email != "alice@example.com" {
			t.Fatalf("expected 'alice@example.com', got %v", result.Email)
		}
	})

	t.Run("optional field nil", func(t *testing.T) {
		value := struct {
			Name  string
			Email *string
		}{Name: "Bob"}

		var result User
		err := schema.Parse(value, &result)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if result.Email != nil {
			t.Fatalf("expected nil Email, got %v", *result.Email)
		}
	})

	t.Run("invalid optional field", func(t *testing.T) {
		value := struct {
			Name  string
			Email *string
		}{Name: "Alice", Email: new("bad")}

		var result User
		err := schema.Parse(value, &result)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
	})
}

func TestOptionalSchemaPanics(t *testing.T) {
	t.Run("non-pointer target", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Fatal("expected panic")
			}
		}()
		var target string
		_ = Optional(String()).Parse("hello", target)
	})

	t.Run("non-pointer element", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Fatal("expected panic")
			}
		}()
		var target string
		_ = Optional(String()).Parse("hello", &target)
	})
}
