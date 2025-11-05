package discovery

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Test parsing a valid session file
func TestParseValidSession(t *testing.T) {
	// Create a temporary test session file
	tempDir := t.TempDir()
	sessionFile := filepath.Join(tempDir, "test-session-123.jsonl")

	// Create test JSONL content
	content := `{"type":"summary","summary":"Test Session Title","leafUuid":"leaf-123","timestamp":"2024-01-01T10:00:00Z"}
{"type":"message","role":"user","content":"Hello","timestamp":"2024-01-01T10:00:00Z","cwd":"/Users/test/project","version":"1.0.0"}
{"type":"message","role":"assistant","content":"Hi there","timestamp":"2024-01-01T10:01:00Z","metadata":{"gitBranch":"main"}}
{"type":"message","role":"user","content":"How are you?","timestamp":"2024-01-01T10:02:00Z"}
`

	err := os.WriteFile(sessionFile, []byte(content), 0644)
	if err != nil {
		t.Fatalf("Failed to create test session file: %v", err)
	}

	// Parse the session
	session, err := ParseSession(sessionFile)
	if err != nil {
		t.Fatalf("Failed to parse session: %v", err)
	}

	// Verify basic fields
	if session.UUID != "test-session-123" {
		t.Errorf("Expected UUID 'test-session-123', got '%s'", session.UUID)
	}

	if session.Title != "Test Session Title" {
		t.Errorf("Expected title 'Test Session Title', got '%s'", session.Title)
	}

	if session.LeafUUID != "leaf-123" {
		t.Errorf("Expected leafUUID 'leaf-123', got '%s'", session.LeafUUID)
	}

	if session.MessageCount != 3 {
		t.Errorf("Expected message count 3, got %d", session.MessageCount)
	}

	if session.Cwd != "/Users/test/project" {
		t.Errorf("Expected cwd '/Users/test/project', got '%s'", session.Cwd)
	}

	if session.GitBranch != "main" {
		t.Errorf("Expected git branch 'main', got '%s'", session.GitBranch)
	}

	if session.Version != "1.0.0" {
		t.Errorf("Expected version '1.0.0', got '%s'", session.Version)
	}

	if session.IsCorrupted {
		t.Error("Session should not be marked as corrupted")
	}

	if session.IsBlank {
		t.Error("Session should not be marked as blank")
	}
}

// Test extracting session metadata
func TestExtractMetadata(t *testing.T) {
	lines := []map[string]interface{}{
		{"type": "summary", "summary": "Test", "timestamp": "2024-01-01T10:00:00Z"},
		{"type": "message", "content": "First message", "timestamp": "2024-01-01T10:00:00Z"},
		{"type": "message", "content": "Second message", "timestamp": "2024-01-01T10:05:00Z"},
		{"type": "file_snapshot", "content": "ignored", "timestamp": "2024-01-01T10:03:00Z"},
	}

	createdAt, lastModifiedAt, messageCount := ExtractMetadata(lines)

	if messageCount != 2 {
		t.Errorf("Expected message count 2 (excluding summary and file_snapshot), got %d", messageCount)
	}

	expectedCreated, _ := time.Parse(time.RFC3339, "2024-01-01T10:00:00Z")
	if !createdAt.Equal(expectedCreated) {
		t.Errorf("Expected createdAt %v, got %v", expectedCreated, createdAt)
	}

	expectedLast, _ := time.Parse(time.RFC3339, "2024-01-01T10:05:00Z")
	if !lastModifiedAt.Equal(expectedLast) {
		t.Errorf("Expected lastModifiedAt %v, got %v", expectedLast, lastModifiedAt)
	}
}

// Test handling malformed JSON
func TestParseMalformedJSON(t *testing.T) {
	tempDir := t.TempDir()
	sessionFile := filepath.Join(tempDir, "malformed-session.jsonl")

	// Create JSONL with some malformed lines
	content := `{"type":"summary","summary":"Test","leafUuid":"leaf-123"}
{invalid json line}
{"type":"message","content":"Valid message"}
`

	err := os.WriteFile(sessionFile, []byte(content), 0644)
	if err != nil {
		t.Fatalf("Failed to create test session file: %v", err)
	}

	// Parse should still succeed, skipping malformed lines
	session, err := ParseSession(sessionFile)
	if err != nil {
		t.Fatalf("Failed to parse session: %v", err)
	}

	// Should have parsed valid lines
	if session.Title != "Test" {
		t.Errorf("Expected to extract title from valid summary line")
	}

	if session.MessageCount != 1 {
		t.Errorf("Expected message count 1 (excluding malformed line), got %d", session.MessageCount)
	}
}

// Test identifying blank sessions
func TestIdentifyBlankSession(t *testing.T) {
	tempDir := t.TempDir()
	sessionFile := filepath.Join(tempDir, "blank-session.jsonl")

	// Create session with only summary
	content := `{"type":"summary","summary":"Empty Session","leafUuid":"leaf-456"}
`

	err := os.WriteFile(sessionFile, []byte(content), 0644)
	if err != nil {
		t.Fatalf("Failed to create test session file: %v", err)
	}

	session, err := ParseSession(sessionFile)
	if err != nil {
		t.Fatalf("Failed to parse session: %v", err)
	}

	if !session.IsBlank {
		t.Error("Session should be marked as blank")
	}
}

// Test extracting summary
func TestExtractSummary(t *testing.T) {
	lines := []map[string]interface{}{
		{"type": "message", "content": "Regular message"},
		{"type": "summary", "summary": "My Session Title", "leafUuid": "leaf-789"},
		{"type": "message", "content": "Another message"},
	}

	title, leafUUID, err := ExtractSummary(lines)
	if err != nil {
		t.Fatalf("Failed to extract summary: %v", err)
	}

	if title != "My Session Title" {
		t.Errorf("Expected title 'My Session Title', got '%s'", title)
	}

	if leafUUID != "leaf-789" {
		t.Errorf("Expected leafUUID 'leaf-789', got '%s'", leafUUID)
	}
}

// Test extracting context information
func TestExtractContext(t *testing.T) {
	lines := []map[string]interface{}{
		{
			"type":    "message",
			"cwd":     "/Users/test/myproject",
			"version": "2.0.0",
		},
		{
			"type": "message",
			"metadata": map[string]interface{}{
				"gitBranch": "feature/test",
			},
		},
	}

	cwd, gitBranch, version := ExtractContext(lines)

	if cwd != "/Users/test/myproject" {
		t.Errorf("Expected cwd '/Users/test/myproject', got '%s'", cwd)
	}

	if gitBranch != "feature/test" {
		t.Errorf("Expected git branch 'feature/test', got '%s'", gitBranch)
	}

	if version != "2.0.0" {
		t.Errorf("Expected version '2.0.0', got '%s'", version)
	}
}
