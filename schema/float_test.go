package s

import "testing"

func TestFloatSchema(t *testing.T) {
	tests := []struct {
		name     string
		schema   FloatSchema
		value    any
		wantErr  bool
		errCodes []string
	}{
		{
			name:    "valid",
			schema:  Float(),
			value:   3.14,
			wantErr: false,
		},
		{
			name:     "invalid type",
			schema:   Float(),
			value:    "not-a-float",
			wantErr:  true,
			errCodes: []string{"invalid_type"},
		},
		{
			name:     "min fails",
			schema:   Float().Min(5.0),
			value:    3.14,
			wantErr:  true,
			errCodes: []string{"too_small"},
		},
		{
			name:    "min valid",
			schema:  Float().Min(5.0),
			value:   5.0,
			wantErr: false,
		},
		{
			name:     "max fails",
			schema:   Float().Max(10.0),
			value:    15.5,
			wantErr:  true,
			errCodes: []string{"too_big"},
		},
		{
			name:    "max valid",
			schema:  Float().Max(10.0),
			value:   5.0,
			wantErr: false,
		},
		{
			name:     "min and max both fail",
			schema:   Float().Min(10.0).Max(5.0),
			value:    7.5,
			wantErr:  true,
			errCodes: []string{"too_small", "too_big"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got float64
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