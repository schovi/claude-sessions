package discovery

import (
	"os"
	"path/filepath"
	"testing"
)

// Test registry session lookup
func TestRegistryLookup(t *testing.T) {
	// This is tested in models_test.go, but we verify the integration here
	tempDir := t.TempDir()
	projectDir := filepath.Join(tempDir, "projects", "-Users-test-project")
	err := os.MkdirAll(projectDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create test project directory: %v", err)
	}

	// Create a test session file
	sessionFile := filepath.Join(projectDir, "test-session-uuid.jsonl")
	content := `{"type":"summary","summary":"Test Session","leafUuid":"leaf-123"}
{"type":"message","content":"Hello","timestamp":"2024-01-01T10:00:00Z"}
{"type":"message","content":"World","timestamp":"2024-01-01T10:01:00Z"}
`
	err = os.WriteFile(sessionFile, []byte(content), 0644)
	if err != nil {
		t.Fatalf("Failed to create test session file: %v", err)
	}

	// Parse sessions
	sessions, err := ParseProjectSessions(projectDir)
	if err != nil {
		t.Fatalf("Failed to parse project sessions: %v", err)
	}

	if len(sessions) != 1 {
		t.Fatalf("Expected 1 session, got %d", len(sessions))
	}

	if sessions[0].UUID != "test-session-uuid" {
		t.Errorf("Expected UUID 'test-session-uuid', got '%s'", sessions[0].UUID)
	}
}

// Test concurrent session parsing
func TestConcurrentParsing(t *testing.T) {
	tempDir := t.TempDir()
	projectDir := filepath.Join(tempDir, "projects", "-Users-test-project")
	err := os.MkdirAll(projectDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create test project directory: %v", err)
	}

	// Create multiple test session files
	for i := 1; i <= 5; i++ {
		sessionFile := filepath.Join(projectDir, filepath.Base(tempDir)+"-session-"+string(rune('0'+i))+".jsonl")
		content := `{"type":"summary","summary":"Test Session","leafUuid":"leaf-123"}
{"type":"message","content":"Hello","timestamp":"2024-01-01T10:00:00Z"}
`
		err = os.WriteFile(sessionFile, []byte(content), 0644)
		if err != nil {
			t.Fatalf("Failed to create test session file: %v", err)
		}
	}

	// Parse sessions concurrently
	sessions, err := ParseProjectSessions(projectDir)
	if err != nil {
		t.Fatalf("Failed to parse project sessions: %v", err)
	}

	if len(sessions) != 5 {
		t.Errorf("Expected 5 sessions, got %d", len(sessions))
	}
}

// Test discovery orchestrator with empty projects
func TestDiscoverWithNoProjects(t *testing.T) {
	// This test will skip if Claude home doesn't exist
	_, err := FindClaudeHome()
	if err == ErrClaudeHomeNotFound {
		t.Skip("Claude home not found, skipping discovery test")
	}

	// The actual discovery will work with real data if available
	// This is more of an integration test
	registry, settings, stats, err := DiscoverAllSessions()
	if err != nil {
		t.Fatalf("Discovery failed: %v", err)
	}

	if registry == nil {
		t.Error("Expected registry to be non-nil")
	}

	if settings == nil {
		t.Error("Expected settings to be non-nil")
	}

	if stats == nil {
		t.Error("Expected stats to be non-nil")
	}

	// Log stats for visibility
	t.Logf("Discovery stats: %d projects, %d sessions (%d corrupted, %d blank)",
		stats.ProjectsFound, stats.SessionsFound, stats.CorruptedCount, stats.BlankCount)
}
