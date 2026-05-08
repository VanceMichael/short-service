package shortener

import (
	"testing"
	"time"
)

func TestNewSnowflakeGenerator(t *testing.T) {
	tests := []struct {
		name     string
		workerID int64
		wantErr  bool
	}{
		{"valid worker ID 0", 0, false},
		{"valid worker ID 1023", 1023, false},
		{"valid worker ID 500", 500, false},
		{"invalid negative worker ID", -1, true},
		{"invalid worker ID 1024", 1024, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewSnowflakeGenerator(tt.workerID)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewSnowflakeGenerator() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestSnowflakeGenerator_Generate(t *testing.T) {
	g, err := NewSnowflakeGenerator(1)
	if err != nil {
		t.Fatalf("NewSnowflakeGenerator() error = %v", err)
	}

	codes := make(map[string]bool)
	for i := 0; i < 100; i++ {
		code, err := g.Generate("test")
		if err != nil {
			t.Errorf("Generate() error = %v", err)
			return
		}

		if code == "" {
			t.Error("Generate() returned empty code")
		}

		if codes[code] {
			t.Errorf("Generate() returned duplicate code: %v", code)
		}
		codes[code] = true

		for _, c := range code {
			if !isValidBase62Char(c) {
				t.Errorf("Generate() code contains invalid character: %v", c)
			}
		}
	}
}

func TestSnowflakeGenerator_Generate_Concurrency(t *testing.T) {
	g, err := NewSnowflakeGenerator(1)
	if err != nil {
		t.Fatalf("NewSnowflakeGenerator() error = %v", err)
	}

	const goroutines = 10
	const codesPerGoroutine = 100

	codesChan := make(chan string, goroutines*codesPerGoroutine)
	done := make(chan bool, goroutines)

	for i := 0; i < goroutines; i++ {
		go func() {
			for j := 0; j < codesPerGoroutine; j++ {
				code, _ := g.Generate("test")
				codesChan <- code
			}
			done <- true
		}()
	}

	for i := 0; i < goroutines; i++ {
		<-done
	}
	close(codesChan)

	codes := make(map[string]bool)
	for code := range codesChan {
		if codes[code] {
			t.Errorf("Concurrency test: duplicate code generated: %v", code)
		}
		codes[code] = true
	}

	expectedCount := goroutines * codesPerGoroutine
	if len(codes) != expectedCount {
		t.Errorf("Concurrency test: expected %v unique codes, got %v", expectedCount, len(codes))
	}
}

func TestSnowflakeGenerator_Generate_Monotonic(t *testing.T) {
	g, err := NewSnowflakeGenerator(1)
	if err != nil {
		t.Fatalf("NewSnowflakeGenerator() error = %v", err)
	}

	code1, _ := g.Generate("test")
	time.Sleep(1 * time.Millisecond)
	code2, _ := g.Generate("test")

	if code1 == code2 {
		t.Error("Generate() should produce different codes for sequential calls")
	}
}
