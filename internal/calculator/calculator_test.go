package calculator

import "testing"

func TestCalculate(t *testing.T) {
	calc := New()
	
	tests := []struct {
		name      string
		operation string
		a, b      float64
		want      float64
		wantErr   bool
	}{
		{"add positive", "add", 5, 3, 8, false},
		{"subtract", "subtract", 10, 4, 6, false},
		{"multiply", "multiply", 6, 7, 42, false},
		{"divide", "divide", 20, 4, 5, false},
		{"divide by zero", "divide", 10, 0, 0, true},
		{"unknown operation", "modulo", 10, 3, 0, true},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := calc.Calculate(tt.operation, tt.a, tt.b)
			if (err != nil) != tt.wantErr {
				t.Errorf("Calculate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("Calculate() = %v, want %v", got, tt.want)
			}
		})
	}
}
