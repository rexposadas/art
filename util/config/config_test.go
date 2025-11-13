package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDefault(t *testing.T) {
	cfg := Default()

	tests := []struct {
		name   string
		check  func(Config) bool
		errMsg string
	}{
		{
			name: "has valid output prefix",
			check: func(c Config) bool {
				return c.Out.Prefix == "sample"
			},
			errMsg: "expected prefix 'sample', got '%s'",
		},
		{
			name: "has valid output directory",
			check: func(c Config) bool {
				return c.Out.Dir == "output"
			},
			errMsg: "expected dir 'output', got '%s'",
		},
		{
			name: "has valid canvas width",
			check: func(c Config) bool {
				return c.Canvas.Width == 300
			},
			errMsg: "expected width 300, got %d",
		},
		{
			name: "has valid canvas height",
			check: func(c Config) bool {
				return c.Canvas.Height == 300
			},
			errMsg: "expected height 300, got %d",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !tt.check(cfg) {
				t.Errorf(tt.errMsg, cfg)
			}
		})
	}
}

func TestNewWithValidFile(t *testing.T) {
	// Create a temporary config file
	tmpFile, err := os.CreateTemp("", "config_*.json")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	// Write test config
	testConfig := `{
  "out": {
    "prefix": "test",
    "dir": "test_output"
  },
  "canvas": {
    "width": 512,
    "height": 768
  }
}`

	if _, err := tmpFile.WriteString(testConfig); err != nil {
		t.Fatalf("failed to write to temp file: %v", err)
	}
	tmpFile.Close()

	// Test loading the config
	cfg := New(tmpFile.Name())

	tests := []struct {
		name  string
		check func(Config) bool
		want  interface{}
	}{
		{
			name: "loads correct prefix",
			check: func(c Config) bool {
				return c.Out.Prefix == "test"
			},
		},
		{
			name: "loads correct directory",
			check: func(c Config) bool {
				return c.Out.Dir == "test_output"
			},
		},
		{
			name: "loads correct canvas width",
			check: func(c Config) bool {
				return c.Canvas.Width == 512
			},
		},
		{
			name: "loads correct canvas height",
			check: func(c Config) bool {
				return c.Canvas.Height == 768
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !tt.check(cfg) {
				t.Errorf("config check failed for: %s", tt.name)
			}
		})
	}
}

func TestNewWithEmptyFilename(t *testing.T) {
	// When filename is empty, should return default config
	cfg := New("")

	if cfg.Out.Prefix != "sample" {
		t.Errorf("expected default prefix 'sample', got '%s'", cfg.Out.Prefix)
	}

	if cfg.Out.Dir != "output" {
		t.Errorf("expected default dir 'output', got '%s'", cfg.Out.Dir)
	}

	if cfg.Canvas.Width != 300 {
		t.Errorf("expected default width 300, got %d", cfg.Canvas.Width)
	}
}

func TestNewWithInvalidFile(t *testing.T) {
	// Test with non-existent file should trigger fatal
	// We'll skip this as it uses log.Fatalf which is hard to test
	// In production code, consider returning error instead of log.Fatal
	t.Skip("skipping test that calls log.Fatal")
}

func TestOutURL(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "art_test_*")
	if err != nil {
		t.Fatalf("failed to create temp directory: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	cfg := Config{
		Out: Out{
			Prefix: "test",
			Dir:    tmpDir,
		},
		Canvas: Canvas{
			Width:  1024,
			Height: 768,
		},
	}

	url := cfg.OutURL()

	tests := []struct {
		name  string
		check func(string) bool
		desc  string
	}{
		{
			name: "output URL contains directory",
			check: func(u string) bool {
				rel, err := filepath.Rel(tmpDir, u)
				return err == nil && !strings.HasPrefix(rel, "..")
			},
			desc: "path should start with temp directory",
		},
		{
			name: "output URL contains prefix",
			check: func(u string) bool {
				return contains(u, "test")
			},
			desc: "path should contain prefix 'test'",
		},
		{
			name: "output URL contains canvas dimensions",
			check: func(u string) bool {
				return contains(u, "1024x768")
			},
			desc: "path should contain canvas dimensions",
		},
		{
			name: "output URL ends with .png",
			check: func(u string) bool {
				return filepath.Ext(u) == ".png"
			},
			desc: "path should end with .png extension",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !tt.check(url) {
				t.Errorf("%s. got: %s", tt.desc, url)
			}
		})
	}
}

func TestOutURLWithEmptyDir(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "art_test_*")
	if err != nil {
		t.Fatalf("failed to create temp directory: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Change to temp directory for this test
	oldCwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get current directory: %v", err)
	}
	defer func() {
		if err := os.Chdir(oldCwd); err != nil {
			t.Logf("failed to restore directory: %v", err)
		}
	}()

	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to change directory: %v", err)
	}

	cfg := Config{
		Out: Out{
			Prefix: "test",
			Dir:    "", // Empty dir should default to "output"
		},
		Canvas: Canvas{
			Width:  512,
			Height: 512,
		},
	}

	url := cfg.OutURL()

	if !contains(url, "output") {
		t.Errorf("expected 'output' directory in path, got: %s", url)
	}
}

func TestOutURLCreatesDirectory(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "art_test_*")
	if err != nil {
		t.Fatalf("failed to create temp directory: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	outputDir := filepath.Join(tmpDir, "new_output_dir")

	cfg := Config{
		Out: Out{
			Prefix: "test",
			Dir:    outputDir,
		},
		Canvas: Canvas{
			Width:  256,
			Height: 256,
		},
	}

	cfg.OutURL()

	// Check if directory was created
	if _, err := os.Stat(outputDir); os.IsNotExist(err) {
		t.Errorf("expected directory to be created at %s", outputDir)
	}
}

// Helper function to check if string contains substring
func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
