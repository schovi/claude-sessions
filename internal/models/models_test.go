package models

import (
	"testing"
	"time"
)

// Test Session struct creation and field access
func TestSessionCreation(t *testing.T) {
	now := time.Now()
	session := &Session{
		UUID:           "test-uuid-123",
		Title:          "Test Session",
		LeafUUID:       "leaf-uuid-456",
		ProjectPath:    "/Users/test/project",
		CreatedAt:      now,
		LastModifiedAt: now,
		MessageCount:   10,
		Cwd:            "/Users/test/project",
		GitBranch:      "main",
		Version:        "1.0.0",
		IsCorrupted:    false,
		IsBlank:        false,
		FilePath:       "/path/to/session.jsonl",
	}

	if session.UUID != "test-uuid-123" {
		t.Errorf("Expected UUID 'test-uuid-123', got '%s'", session.UUID)
	}
	if session.Title != "Test Session" {
		t.Errorf("Expected Title 'Test Session', got '%s'", session.Title)
	}
	if session.MessageCount != 10 {
		t.Errorf("Expected MessageCount 10, got %d", session.MessageCount)
	}
}

// Test Project struct session management
func TestProjectAddSession(t *testing.T) {
	project := &Project{
		Path:        "/Users/test/project",
		EncodedName: "-Users-test-project",
		Sessions:    make([]*Session, 0),
	}

	session1 := &Session{UUID: "session-1", Title: "First Session"}
	session2 := &Session{UUID: "session-2", Title: "Second Session"}

	project.AddSession(session1)
	if project.SessionCount != 1 {
		t.Errorf("Expected SessionCount 1 after adding first session, got %d", project.SessionCount)
	}

	project.AddSession(session2)
	if project.SessionCount != 2 {
		t.Errorf("Expected SessionCount 2 after adding second session, got %d", project.SessionCount)
	}

	if len(project.Sessions) != 2 {
		t.Errorf("Expected 2 sessions in slice, got %d", len(project.Sessions))
	}
}

// Test Registry creation and basic operations
func TestRegistryOperations(t *testing.T) {
	registry := NewRegistry()

	project := &Project{
		Path:        "/Users/test/project",
		EncodedName: "-Users-test-project",
		Sessions:    make([]*Session, 0),
	}

	session1 := &Session{UUID: "session-1", Title: "First Session"}
	session2 := &Session{UUID: "session-2", Title: "Second Session"}

	project.AddSession(session1)
	project.AddSession(session2)
	registry.AddProject(project)

	// Test project lookup
	foundProject := registry.GetProjectByPath("/Users/test/project")
	if foundProject == nil {
		t.Error("Expected to find project by path, got nil")
	}
	if foundProject != nil && foundProject.Path != "/Users/test/project" {
		t.Errorf("Expected project path '/Users/test/project', got '%s'", foundProject.Path)
	}

	// Test session lookup
	foundSession := registry.GetSessionByUUID("session-1")
	if foundSession == nil {
		t.Error("Expected to find session by UUID, got nil")
	}
	if foundSession != nil && foundSession.UUID != "session-1" {
		t.Errorf("Expected session UUID 'session-1', got '%s'", foundSession.UUID)
	}

	// Test totals
	if registry.TotalProjects() != 1 {
		t.Errorf("Expected 1 project, got %d", registry.TotalProjects())
	}
	if registry.TotalSessions() != 2 {
		t.Errorf("Expected 2 sessions, got %d", registry.TotalSessions())
	}
}

// Test Registry returns all projects
func TestRegistryGetAllProjects(t *testing.T) {
	registry := NewRegistry()

	project1 := &Project{Path: "/path/1", EncodedName: "-path-1"}
	project2 := &Project{Path: "/path/2", EncodedName: "-path-2"}

	registry.AddProject(project1)
	registry.AddProject(project2)

	projects := registry.GetAllProjects()
	if len(projects) != 2 {
		t.Errorf("Expected 2 projects, got %d", len(projects))
	}
}
