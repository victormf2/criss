package s

import "testing"

func TestStringSchema(t *testing.T) {
	tests := []struct {
		name     string
		schema   StringSchema
		value    any
		wantErr  bool
		errCodes []string
	}{
		{
			name:    "valid",
			schema:  String(),
			value:   "hello",
			wantErr: false,
		},
		{
			name:     "invalid type",
			schema:   String(),
			value:    123,
			wantErr:  true,
			errCodes: []string{"invalid_type"},
		},
		{
			name:     "min fails",
			schema:   String().Min(3),
			value:    "ab",
			wantErr:  true,
			errCodes: []string{"too_small"},
		},
		{
			name:    "min valid",
			schema:  String().Min(2),
			value:   "abc",
			wantErr: false,
		},
		{
			name:     "max fails",
			schema:   String().Max(2),
			value:    "abcdef",
			wantErr:  true,
			errCodes: []string{"too_big"},
		},
		{
			name:    "max valid",
			schema:  String().Max(10),
			value:   "hello",
			wantErr: false,
		},
		{
			name:    "email valid",
			schema:  String().Email(),
			value:   "user@example.com",
			wantErr: false,
		},
		{
			name:     "email invalid",
			schema:   String().Email(),
			value:    "not-an-email",
			wantErr:  true,
			errCodes: []string{"invalid_email"},
		},
		{
			name:     "min and max both fail",
			schema:   String().Min(5).Max(2),
			value:    "abc",
			wantErr:  true,
			errCodes: []string{"too_small", "too_big"},
		},
		{
			name:     "multiple errors",
			schema:   String().Min(5).Email(),
			value:    "ab",
			wantErr:  true,
			errCodes: []string{"too_small", "invalid_email"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got string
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