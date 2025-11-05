package config

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/schovi/claude-sessions/internal/models"
)

// ParseSettings reads and parses the global Claude settings.json file
func ParseSettings(settingsPath string) (*models.Settings, error) {
	// Check if settings file exists
	if _, err := os.Stat(settingsPath); os.IsNotExist(err) {
		// Return default settings if file doesn't exist
		return DefaultSettings(), nil
	}

	// Read settings file
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		return DefaultSettings(), err
	}

	// Parse JSON
	var settings models.Settings
	if err := json.Unmarshal(data, &settings); err != nil {
		// Return default settings on parse error
		return DefaultSettings(), err
	}

	// Ensure enabledPlugins map is initialized
	if settings.EnabledPlugins == nil {
		settings.EnabledPlugins = make(map[string]bool)
	}

	return &settings, nil
}

// DefaultSettings returns default Claude settings
func DefaultSettings() *models.Settings {
	return &models.Settings{
		Permissions: models.Permissions{
			Allow: []string{},
			Deny:  []string{},
			Ask:   []string{},
		},
		EnabledPlugins: make(map[string]bool),
		MCPServers:     []models.MCPServer{},
		StatusLine:     nil,
	}
}

// GetSettingsPath returns the path to the settings.json file
func GetSettingsPath(claudeHome string) string {
	return filepath.Join(claudeHome, "settings.json")
}
