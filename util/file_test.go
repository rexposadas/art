package util

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEnsureDirCreatesSingleDirectory(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "art_test_*")
	if err != nil {
		t.Fatalf("failed to create temp directory: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create a path to a new directory
	newDir := filepath.Join(tmpDir, "test_dir")

	// Directory should not exist yet
	if _, err := os.Stat(newDir); err == nil {
		t.Fatalf("test directory should not exist initially")
	}

	// Call EnsureDir
	err = EnsureDir(newDir)
	if err != nil {
		t.Errorf("EnsureDir() returned unexpected error: %v", err)
	}

	// Directory should now exist
	if _, err := os.Stat(newDir); os.IsNotExist(err) {
		t.Errorf("EnsureDir() failed to create directory at %s", newDir)
	}
}

func TestEnsureDirWithExistingDirectory(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "art_test_*")
	if err != nil {
		t.Fatalf("failed to create temp directory: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Call EnsureDir on existing directory should succeed
	err = EnsureDir(tmpDir)
	if err != nil {
		t.Errorf("EnsureDir() on existing directory returned error: %v", err)
	}

	// Directory should still exist
	if _, err := os.Stat(tmpDir); os.IsNotExist(err) {
		t.Errorf("Directory was removed: %s", tmpDir)
	}
}

func TestEnsureDirCreatesNestedDirectories(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "art_test_*")
	if err != nil {
		t.Fatalf("failed to create temp directory: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create nested path
	nestedDir := filepath.Join(tmpDir, "level1", "level2", "level3")

	// Call EnsureDir with nested path
	err = EnsureDir(nestedDir)
	if err != nil {
		t.Errorf("EnsureDir() with nested path returned error: %v", err)
	}

	// All nested directories should exist
	if _, err := os.Stat(nestedDir); os.IsNotExist(err) {
		t.Errorf("EnsureDir() failed to create nested directories at %s", nestedDir)
	}
}

func TestEnsureDirWithCurrentDirectory(t *testing.T) {
	// Test with current directory "."
	err := EnsureDir(".")
	if err != nil {
		t.Errorf("EnsureDir(\".\") returned error: %v", err)
	}
}

func TestEnsureDirWithAbsolutePath(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "art_test_*")
	if err != nil {
		t.Fatalf("failed to create temp directory: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create absolute path
	absDir := filepath.Join(tmpDir, "absolute", "path")

	err = EnsureDir(absDir)
	if err != nil {
		t.Errorf("EnsureDir() with absolute path returned error: %v", err)
	}

	// Directory should exist
	if _, err := os.Stat(absDir); os.IsNotExist(err) {
		t.Errorf("EnsureDir() failed with absolute path: %s", absDir)
	}
}

func TestEnsureDirMultipleCalls(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "art_test_*")
	if err != nil {
		t.Fatalf("failed to create temp directory: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	newDir := filepath.Join(tmpDir, "multi_call_dir")

	// First call should create directory
	err = EnsureDir(newDir)
	if err != nil {
		t.Errorf("first EnsureDir() call returned error: %v", err)
	}

	// Second call on same directory should also succeed
	err = EnsureDir(newDir)
	if err != nil {
		t.Errorf("second EnsureDir() call returned error: %v", err)
	}

	// Directory should still exist and be accessible
	if _, err := os.Stat(newDir); os.IsNotExist(err) {
		t.Errorf("Directory was removed after multiple calls: %s", newDir)
	}
}
