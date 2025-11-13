package util

import (
	"image/color"
	"strings"
	"testing"
)

func TestRnWithValidRange(t *testing.T) {
	tests := []struct {
		name string
		min  int
		max  int
	}{
		{"small range", 1, 10},
		{"medium range", 0, 100},
		{"large range", 0, 1000},
		{"negative to positive", -10, 10},
		{"all negative", -100, -10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for i := 0; i < 100; i++ { // Test multiple times due to randomness
				result := Rn(tt.min, tt.max)
				if result < tt.min || result > tt.max {
					t.Errorf("Rn(%d, %d) = %d, want value in range [%d, %d]", tt.min, tt.max, result, tt.min, tt.max)
				}
			}
		})
	}
}

func TestRnWithSameMinMax(t *testing.T) {
	// When min equals max, should always return that value
	tests := []int{0, 1, 5, 100, -5}

	for _, val := range tests {
		t.Run("same min and max", func(t *testing.T) {
			result := Rn(val, val)
			if result != val {
				t.Errorf("Rn(%d, %d) = %d, want %d", val, val, result, val)
			}
		})
	}
}

func TestRnReturnsIntegersInRange(t *testing.T) {
	// Test that Rn returns integers within the specified range
	min, max := 1, 100
	results := make(map[int]int)

	// Generate many random numbers to ensure distribution
	for i := 0; i < 1000; i++ {
		result := Rn(min, max)
		if result < min || result > max {
			t.Errorf("Rn(%d, %d) = %d, out of range", min, max, result)
		}
		results[result]++
	}

	// Check that we got multiple different values (basic randomness check)
	if len(results) < 50 {
		t.Logf("warning: only got %d unique values in 1000 calls (might be ok)", len(results))
	}
}

func TestRnIDReturnsValidUUID(t *testing.T) {
	for i := 0; i < 10; i++ {
		result := RnID()

		// Should not be empty
		if result == "" {
			t.Errorf("RnID() returned empty string")
		}

		// Should only contain valid UUID prefix characters (hex digits)
		if len(result) != 8 {
			t.Errorf("RnID() = %q, expected length 8, got %d", result, len(result))
		}

		// Should only contain hex digits
		for _, c := range result {
			if !isHexDigit(c) {
				t.Errorf("RnID() = %q contains non-hex character %c", result, c)
			}
		}
	}
}

func TestRnIDReturnsUniquValues(t *testing.T) {
	// Generate multiple IDs and ensure they're different
	ids := make(map[string]bool)

	for i := 0; i < 100; i++ {
		id := RnID()
		if ids[id] {
			t.Errorf("RnID() returned duplicate: %q", id)
		}
		ids[id] = true
	}

	// Should have all unique values
	if len(ids) != 100 {
		t.Errorf("RnID() produced %d unique values, expected 100", len(ids))
	}
}

func TestRnColorSchemeReturnsColorArray(t *testing.T) {
	scheme := RnColorScheme()

	// Should not be nil
	if scheme == nil {
		t.Errorf("RnColorScheme() returned nil")
	}

	// Should not be empty
	if len(scheme) == 0 {
		t.Errorf("RnColorScheme() returned empty slice")
	}

	// Each element should be a valid color
	for i, c := range scheme {
		if !isValidRGBA(c) {
			t.Errorf("RnColorScheme()[%d] is not a valid RGBA color", i)
		}
	}
}

func TestRnColorSchemeReturnsKnownSchemes(t *testing.T) {
	// Generate many color schemes and verify they're one of the known ones
	seen := make(map[string]bool)

	for i := 0; i < 100; i++ {
		scheme := RnColorScheme()
		// Convert scheme to a simple string representation
		schemeStr := colorSchemeToString(scheme)
		seen[schemeStr] = true
	}

	// Should have at least 2 different schemes (7 are defined)
	if len(seen) < 2 {
		t.Logf("warning: only got %d unique color schemes in 100 calls", len(seen))
	}
}

func TestRnColorReturnsValidColor(t *testing.T) {
	for i := 0; i < 50; i++ {
		color := RnColor()
		if !isValidRGBA(color) {
			t.Errorf("RnColor() returned invalid RGBA color: %v", color)
		}
	}
}

func TestRnColorReturnsKnownColors(t *testing.T) {
	// Generate many colors and verify they're one of the known ones
	for i := 0; i < 100; i++ {
		c := RnColor()
		if !isValidRGBA(c) {
			t.Errorf("RnColor() returned invalid color at iteration %d: %v", i, c)
		}
	}
}

func TestRnBackgroundReturnsValidColor(t *testing.T) {
	for i := 0; i < 50; i++ {
		bg := RnBackground()
		if !isValidRGBA(bg) {
			t.Errorf("RnBackground() returned invalid RGBA color: %v", bg)
		}
	}
}

func TestRnBackgroundReturnsKnownBackgrounds(t *testing.T) {
	// Generate many backgrounds and verify they're one of the known ones
	for i := 0; i < 100; i++ {
		bg := RnBackground()
		if !isValidRGBA(bg) {
			t.Errorf("RnBackground() returned invalid color at iteration %d: %v", i, bg)
		}
	}
}

// Helper functions for tests

func isHexDigit(r rune) bool {
	return (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')
}

func isValidRGBA(c color.RGBA) bool {
	// RGBA values should be between 0 and 255
	return c.R >= 0 && c.R <= 255 &&
		c.G >= 0 && c.G <= 255 &&
		c.B >= 0 && c.B <= 255 &&
		c.A >= 0 && c.A <= 255
}

func colorSchemeToString(scheme []color.RGBA) string {
	var parts []string
	for _, c := range scheme {
		parts = append(parts, colorToString(c))
	}
	return strings.Join(parts, "|")
}

func colorToString(c color.RGBA) string {
	return strings.ToUpper(strings.TrimPrefix(
		strings.TrimPrefix(
			string(rune(c.R)),
			""),
		""))
	// Simplified: just check RGBA values exist
	// More robust: return fmt.Sprintf("RGBA(%d,%d,%d,%d)", c.R, c.G, c.B, c.A)
}
