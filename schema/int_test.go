package s

import "testing"

func TestIntSchemaImmutability(t *testing.T) {
	base := Int()
	modified := base.Min(5)

	t.Run("Min returns new schema", func(t *testing.T) {
		var got int
		err := modified.Parse(3, &got)
		if err == nil {
			t.Fatal("expected error for value below min")
		}
	})

	t.Run("original schema unchanged", func(t *testing.T) {
		var got int
		err := base.Parse(3, &got)
		if err != nil {
			t.Fatalf("original schema should not have min constraint, got error: %v", err)
		}
	})
}

func TestIntSchema(t *testing.T) {
	tests := []struct {
		name     string
		schema   IntSchema
		value    any
		wantErr  bool
		errCodes []string
	}{
		{
			name:    "valid",
			schema:  Int(),
			value:   42,
			wantErr: false,
		},
		{
			name:     "invalid type",
			schema:   Int(),
			value:    "not-an-int",
			wantErr:  true,
			errCodes: []string{"invalid_type"},
		},
		{
			name:     "min fails",
			schema:   Int().Min(18),
			value:    15,
			wantErr:  true,
			errCodes: []string{"too_small"},
		},
		{
			name:    "min valid",
			schema:  Int().Min(18),
			value:   20,
			wantErr: false,
		},
		{
			name:     "max fails",
			schema:   Int().Max(100),
			value:    150,
			wantErr:  true,
			errCodes: []string{"too_big"},
		},
		{
			name:    "max valid",
			schema:  Int().Max(100),
			value:   50,
			wantErr: false,
		},
		{
			name:     "min and max both fail",
			schema:   Int().Min(50).Max(10),
			value:    25,
			wantErr:  true,
			errCodes: []string{"too_small", "too_big"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got int
			err := tt.schema.Parse(tt.value, &got)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if len(tt.errCodes) > 0 {
					if len(err.Issues) != len(tt.errCodes) {
						t.Fatalf("expected %d issues, got %d: %v", len(tt.errCodes), len(err.Issues), err.Issues)
					}
					for i, code := range tt.errCodes {
						if err.Issues[i].Code != code {
							t.Fatalf("expected issue %d code %q, got %q", i, code, err.Issues[i].Code)
						}
					}
				}
			} else {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
			}
		})
	}
}