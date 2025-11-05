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
// The encoding uses single dash as path separator, but preserves existing dashes
// by using double dashes (e.g., "my-project" becomes "my--project")
func DecodeProjectPath(encodedName string) string {
	// Remove leading dash
	if strings.HasPrefix(encodedName, "-") {
		encodedName = encodedName[1:]
	}

	// First, replace double dashes with a placeholder to preserve them
	placeholder := "\x00"
	encodedName = strings.ReplaceAll(encodedName, "--", placeholder)

	// Replace single dashes with slashes (path separators)
	result := strings.ReplaceAll(encodedName, "-", "/")

	// Restore double dashes as single dashes (original dashes in names)
	result = strings.ReplaceAll(result, placeholder, "-")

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
