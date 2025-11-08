package discovery

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

var (
	ErrClaudeHomeNotFound = errors.New("claude home directory not found")
	ErrProjectsNotFound   = errors.New("projects directory not found")
)

// FindClaudeHome locates the Claude home directory at ~/.claude/
func FindClaudeHome() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	claudeHome := filepath.Join(homeDir, ".claude")

	// Check if the directory exists
	info, err := os.Stat(claudeHome)
	if err != nil {
		if os.IsNotExist(err) {
			return "", ErrClaudeHomeNotFound
		}
		return "", err
	}

	if !info.IsDir() {
		return "", ErrClaudeHomeNotFound
	}

	return claudeHome, nil
}

// DecodeProjectPath converts an encoded directory name back to a filesystem path
// Example: "-Users-schovi-project" -> "/Users/schovi/project"
// Example: "-Users-schovi--config" -> "/Users/schovi/.config"
//
// Claude's encoding scheme:
// - Path separators (/) are encoded as single dashes (-)
// - Dots (.) in directory names are encoded as double dashes (--)
// - Dashes (-) in directory names are also encoded as single dashes (-)
//
// NOTE: This means dashes and slashes are indistinguishable in the encoding!
// For accurate paths, use the cwd field from session files instead of decoding.
func DecodeProjectPath(encodedName string) string {
	// Remove leading dash
	if strings.HasPrefix(encodedName, "-") {
		encodedName = encodedName[1:]
	}

	// Use a placeholder to preserve dots during transformation
	// Double dash (--) represents a dot at the start of a path segment
	// Example: "-Users-schovi--config" → "/Users/schovi/.config"
	const placeholder = "\x00DOT\x00"

	// First, replace double dashes with placeholder
	// This represents a slash followed by a dot (like /.config)
	encodedName = strings.ReplaceAll(encodedName, "--", placeholder)

	// Replace single dashes with slashes (path separators)
	encodedName = strings.ReplaceAll(encodedName, "-", "/")

	// Finally, replace placeholder with "/." (slash + dot)
	result := strings.ReplaceAll(encodedName, placeholder, "/.")

	return "/" + result
}

// ScanProjectDirectories scans the ~/.claude/projects/ directory and returns
// a list of encoded project directory names
func ScanProjectDirectories(claudeHome string) ([]string, error) {
	projectsDir := filepath.Join(claudeHome, "projects")

	// Check if projects directory exists
	info, err := os.Stat(projectsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, ErrProjectsNotFound
		}
		return nil, err
	}

	if !info.IsDir() {
		return []string{}, ErrProjectsNotFound
	}

	// Read directory contents
	entries, err := os.ReadDir(projectsDir)
	if err != nil {
		return nil, err
	}

	// Filter for directories only
	var projectDirs []string
	for _, entry := range entries {
		if entry.IsDir() {
			projectDirs = append(projectDirs, entry.Name())
		}
	}

	return projectDirs, nil
}
