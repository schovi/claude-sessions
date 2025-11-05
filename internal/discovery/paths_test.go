package discovery

import (
	"os"
	"path/filepath"
	"testing"
)

// Test finding Claude home directory
func TestFindClaudeHome(t *testing.T) {
	claudeHome, err := FindClaudeHome()

	if err != nil {
		// If error is ErrClaudeHomeNotFound, it's okay (fresh installation)
		if err == ErrClaudeHomeNotFound {
			t.Skip("Claude home directory not found (expected for fresh installation)")
		}
		t.Fatalf("Unexpected error finding Claude home: %v", err)
	}

	if claudeHome == "" {
		t.Error("Expected non-empty Claude home path")
	}

	// Verify it ends with .claude
	if filepath.Base(claudeHome) != ".claude" {
		t.Errorf("Expected path to end with '.claude', got '%s'", claudeHome)
	}
}

// Test decoding project directory names
func TestDecodeProjectPath(t *testing.T) {
	tests := []struct {
		encoded  string
		expected string
	}{
		{"-Users-schovi-project", "/Users/schovi/project"},
		{"-home-user-my--project", "/home/user/my-project"}, // Double dash preserves dash in name
		{"-Users-test", "/Users/test"},
		{"Users-test", "/Users/test"}, // Without leading dash
		{"-Users--schovi--project", "/Users-schovi-project"}, // Multiple double dashes
	}

	for _, tt := range tests {
		result := DecodeProjectPath(tt.encoded)
		if result != tt.expected {
			t.Errorf("DecodeProjectPath(%q) = %q, want %q", tt.encoded, result, tt.expected)
		}
	}
}

// Test scanning project directories with test fixtures
func TestScanProjectDirectories(t *testing.T) {
	// Create temporary test directory structure
	tempDir := t.TempDir()
	projectsDir := filepath.Join(tempDir, "projects")
	err := os.Mkdir(projectsDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create test projects directory: %v", err)
	}

	// Create some test project directories
	testProjects := []string{"-Users-test-project1", "-Users-test-project2"}
	for _, proj := range testProjects {
		projPath := filepath.Join(projectsDir, proj)
		err = os.Mkdir(projPath, 0755)
		if err != nil {
			t.Fatalf("Failed to create test project directory: %v", err)
		}
	}

	// Create a file (should be filtered out)
	testFile := filepath.Join(projectsDir, "test-file.txt")
	err = os.WriteFile(testFile, []byte("test"), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Scan the test directory
	projects, err := ScanProjectDirectories(tempDir)
	if err != nil {
		t.Fatalf("Failed to scan project directories: %v", err)
	}

	// Verify we got only directories
	if len(projects) != 2 {
		t.Errorf("Expected 2 project directories, got %d", len(projects))
	}

	// Verify directory names
	found := make(map[string]bool)
	for _, proj := range projects {
		found[proj] = true
	}

	for _, expected := range testProjects {
		if !found[expected] {
			t.Errorf("Expected to find project '%s', but didn't", expected)
		}
	}
}

// Test scanning non-existent projects directory
func TestScanProjectDirectoriesNotFound(t *testing.T) {
	tempDir := t.TempDir()

	_, err := ScanProjectDirectories(tempDir)
	if err != ErrProjectsNotFound {
		t.Errorf("Expected ErrProjectsNotFound, got %v", err)
	}
}
