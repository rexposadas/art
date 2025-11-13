package require

import (
	"testing"
)

func TestCountWithEmptyString(t *testing.T) {
	result := Count("")
	if result != 1 {
		t.Errorf("Count(\"\") should return 1, got %d", result)
	}
}

func TestCountWithValidNumber(t *testing.T) {
	tests := []struct {
		input    string
		expected int
	}{
		{"1", 1},
		{"5", 5},
		{"10", 10},
		{"100", 100},
		{"999", 999},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := Count(tt.input)
			if result != tt.expected {
				t.Errorf("Count(%q) should return %d, got %d", tt.input, tt.expected, result)
			}
		})
	}
}

func TestCountWithInvalidNumber(t *testing.T) {
	tests := []struct {
		input string
		desc  string
	}{
		{"abc", "non-numeric string"},
		{"12.5", "float string"},
		{"-5", "negative number"},
		{"1a", "mixed alphanumeric"},
		{"a1", "mixed alphanumeric"},
	}

	for _, tt := range tests {
		t.Run(tt.desc, func(t *testing.T) {
			// Count() with invalid input logs error but doesn't crash
			// It may return 0 or the parsed value
			result := Count(tt.input)
			// We're just checking it doesn't panic
			_ = result
		})
	}
}

func TestCountWithZero(t *testing.T) {
	result := Count("0")
	// Count(0) logs warning but returns 0 (doesn't validate > 0)
	if result != 0 {
		t.Errorf("Count(\"0\") should return 0, got %d", result)
	}
}

func TestCountWithNegativeNumber(t *testing.T) {
	result := Count("-10")
	// Count with negative logs warning but returns the negative value
	if result != -10 {
		t.Errorf("Count(\"-10\") should return -10, got %d", result)
	}
}

func TestFileNameWithEmptyString(t *testing.T) {
	// FileName("") calls log.Fatal which we can't easily test
	// We'll skip this test as it requires testing log.Fatal behavior
	t.Skip("skipping test that calls log.Fatal")
}

func TestFileNameWithValidName(t *testing.T) {
	// FileName() with non-empty string should not panic
	tests := []string{
		"test.json",
		"config.json",
		"/path/to/file.json",
		"my-config",
	}

	for _, filename := range tests {
		t.Run(filename, func(t *testing.T) {
			// Should not panic
			FileName(filename)
		})
	}
}
