package shortener

import (
	"testing"
)

func TestBase62Generator_Generate(t *testing.T) {
	tests := []struct {
		name   string
		length int
		input  string
	}{
		{"default length 6", 6, "https://example.com"},
		{"custom length 8", 8, "https://example.com"},
		{"short length 4", 4, "https://example.com"},
		{"zero length", 0, "https://example.com"},
		{"negative length", -1, "https://example.com"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewBase62Generator(tt.length)
			code, err := g.Generate(tt.input)
			if err != nil {
				t.Errorf("Generate() error = %v", err)
				return
			}

			expectedLen := tt.length
			if expectedLen <= 0 {
				expectedLen = 6
			}

			if len(code) != expectedLen {
				t.Errorf("Generate() code length = %v, want %v", len(code), expectedLen)
			}

			for _, c := range code {
				if !isValidBase62Char(c) {
					t.Errorf("Generate() code contains invalid character: %v", c)
				}
			}
		})
	}
}

func TestBase62Generator_Generate_Deterministic(t *testing.T) {
	g := NewBase62Generator(6)
	input := "https://example.com"

	code1, err := g.Generate(input)
	if err != nil {
		t.Errorf("First Generate() error = %v", err)
		return
	}

	code2, err := g.Generate(input)
	if err != nil {
		t.Errorf("Second Generate() error = %v", err)
		return
	}

	if code1 != code2 {
		t.Errorf("Generate() not deterministic: got %v and %v", code1, code2)
	}
}

func TestBase62Generator_WithSalt(t *testing.T) {
	g := NewBase62Generator(6)
	input := "https://example.com"
	salt1 := "user1"
	salt2 := "user2"

	code1, err := g.WithSalt(input, salt1)
	if err != nil {
		t.Errorf("WithSalt() with salt1 error = %v", err)
		return
	}

	code2, err := g.WithSalt(input, salt2)
	if err != nil {
		t.Errorf("WithSalt() with salt2 error = %v", err)
		return
	}

	if code1 == code2 {
		t.Errorf("WithSalt() should produce different codes for different salts, but got same: %v", code1)
	}
}

func isValidBase62Char(c rune) bool {
	return (c >= '0' && c <= '9') || (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z')
}
