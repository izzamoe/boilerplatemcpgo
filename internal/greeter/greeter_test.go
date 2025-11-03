package greeter

import "testing"

func TestGreet(t *testing.T) {
	g := New()
	
	tests := []struct {
		name     string
		gname    string
		language string
		want     string
	}{
		{"english", "Alice", "en", "Hello, Alice! 👋"},
		{"spanish", "Bob", "es", "Hola, Bob! 👋"},
		{"french", "Charlie", "fr", "Bonjour, Charlie! 👋"},
		{"indonesian", "Diana", "id", "Halo, Diana! 👋"},
		{"unknown language", "Eve", "de", "Hello, Eve! 👋"},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := g.Greet(tt.gname, tt.language)
			if got != tt.want {
				t.Errorf("Greet() = %v, want %v", got, tt.want)
			}
		})
	}
}
