package s

import "testing"

func TestBoolSchema(t *testing.T) {
	tests := []struct {
		name     string
		schema   BoolSchema
		value    any
		wantErr  bool
		errCodes []string
	}{
		{
			name:    "valid true",
			schema:  Bool(),
			value:   true,
			wantErr: false,
		},
		{
			name:    "valid false",
			schema:  Bool(),
			value:   false,
			wantErr: false,
		},
		{
			name:     "invalid type",
			schema:   Bool(),
			value:    "not-a-bool",
			wantErr:  true,
			errCodes: []string{"invalid_type"},
		},
		{
			name:     "invalid int",
			schema:   Bool(),
			value:    1,
			wantErr:  true,
			errCodes: []string{"invalid_type"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got bool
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