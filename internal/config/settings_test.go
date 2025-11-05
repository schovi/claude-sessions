package config

import (
	"os"
	"path/filepath"
	"testing"
)

// Test parsing valid settings.json
func TestParseSettings(t *testing.T) {
	tempDir := t.TempDir()
	settingsFile := filepath.Join(tempDir, "settings.json")

	// Create test settings file
	content := `{
		"permissions": {
			"allow": ["read", "write"],
			"deny": ["delete"],
			"ask": ["execute"]
		},
		"enabledPlugins": {
			"plugin1": true,
			"plugin2": false
		},
		"mcpServers": [
			{
				"name": "test-server",
				"command": "node",
				"args": ["server.js"],
				"env": {"NODE_ENV": "production"}
			}
		],
		"statusLine": {
			"enabled": true,
			"format": "custom"
		}
	}`

	err := os.WriteFile(settingsFile, []byte(content), 0644)
	if err != nil {
		t.Fatalf("Failed to create test settings file: %v", err)
	}

	// Parse settings
	settings, err := ParseSettings(settingsFile)
	if err != nil {
		t.Fatalf("Failed to parse settings: %v", err)
	}

	// Verify permissions
	if len(settings.Permissions.Allow) != 2 {
		t.Errorf("Expected 2 allow permissions, got %d", len(settings.Permissions.Allow))
	}
	if settings.Permissions.Allow[0] != "read" {
		t.Errorf("Expected first allow permission to be 'read', got '%s'", settings.Permissions.Allow[0])
	}

	// Verify enabled plugins
	if !settings.EnabledPlugins["plugin1"] {
		t.Error("Expected plugin1 to be enabled")
	}
	if settings.EnabledPlugins["plugin2"] {
		t.Error("Expected plugin2 to be disabled")
	}

	// Verify MCP servers
	if len(settings.MCPServers) != 1 {
		t.Errorf("Expected 1 MCP server, got %d", len(settings.MCPServers))
	}
	if settings.MCPServers[0].Name != "test-server" {
		t.Errorf("Expected MCP server name 'test-server', got '%s'", settings.MCPServers[0].Name)
	}

	// Verify status line
	if settings.StatusLine == nil {
		t.Fatal("Expected status line to be present")
	}
	if !settings.StatusLine.Enabled {
		t.Error("Expected status line to be enabled")
	}
}

// Test parsing missing settings.json returns defaults
func TestParseMissingSettings(t *testing.T) {
	tempDir := t.TempDir()
	settingsFile := filepath.Join(tempDir, "nonexistent.json")

	settings, err := ParseSettings(settingsFile)
	if err != nil {
		t.Fatalf("Expected no error for missing settings, got: %v", err)
	}

	// Verify default settings
	if settings == nil {
		t.Fatal("Expected default settings, got nil")
	}

	if settings.EnabledPlugins == nil {
		t.Error("Expected enabled plugins map to be initialized")
	}

	if len(settings.Permissions.Allow) != 0 {
		t.Errorf("Expected empty allow permissions in defaults, got %d", len(settings.Permissions.Allow))
	}
}

// Test default settings
func TestDefaultSettings(t *testing.T) {
	settings := DefaultSettings()

	if settings == nil {
		t.Fatal("Expected default settings, got nil")
	}

	if settings.EnabledPlugins == nil {
		t.Error("Expected enabled plugins map to be initialized")
	}

	if settings.MCPServers == nil {
		t.Error("Expected MCP servers slice to be initialized")
	}
}
