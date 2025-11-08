package discovery

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"

	"github.com/schovi/claude-sessions/internal/config"
	"github.com/schovi/claude-sessions/internal/models"
)

// DiscoveryStats contains statistics from the discovery process
type DiscoveryStats struct {
	ProjectsFound    int
	SessionsFound    int
	CorruptedCount   int
	BlankCount       int
	DirectoriesScanned int
}

// ParseProjectSessions parses all session files in a project directory concurrently
func ParseProjectSessions(projectDir string) ([]*models.Session, error) {
	// List all JSONL files in the project directory
	entries, err := os.ReadDir(projectDir)
	if err != nil {
		return nil, err
	}

	// Filter for JSONL files
	var sessionFiles []string
	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".jsonl" {
			sessionFiles = append(sessionFiles, filepath.Join(projectDir, entry.Name()))
		}
	}

	if len(sessionFiles) == 0 {
		return []*models.Session{}, nil
	}

	// Use buffered channel to limit concurrent file reads
	const maxConcurrent = 10
	semaphore := make(chan struct{}, maxConcurrent)
	var wg sync.WaitGroup
	var mu sync.Mutex

	sessions := make([]*models.Session, 0, len(sessionFiles))

	for _, filePath := range sessionFiles {
		wg.Add(1)
		go func(fp string) {
			defer wg.Done()

			// Acquire semaphore
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			// Parse session
			session, err := ParseSession(fp)
			if err != nil {
				// Log error but continue
				log.Printf("Warning: failed to parse session %s: %v", fp, err)
			}

			// Add to sessions slice (protected by mutex)
			mu.Lock()
			sessions = append(sessions, session)
			mu.Unlock()
		}(filePath)
	}

	wg.Wait()

	return sessions, nil
}

// DiscoverAllSessions discovers all Claude sessions and builds the registry
func DiscoverAllSessions() (*models.Registry, *models.Settings, *DiscoveryStats, error) {
	stats := &DiscoveryStats{}

	// Find Claude home directory
	claudeHome, err := FindClaudeHome()
	if err != nil {
		return nil, nil, stats, fmt.Errorf("failed to find Claude home: %w", err)
	}

	// Scan project directories
	projectDirs, err := ScanProjectDirectories(claudeHome)
	if err != nil {
		if err == ErrProjectsNotFound {
			// No projects found, return empty registry
			registry := models.NewRegistry()
			settings := config.DefaultSettings()
			return registry, settings, stats, nil
		}
		return nil, nil, stats, fmt.Errorf("failed to scan project directories: %w", err)
	}

	stats.DirectoriesScanned = len(projectDirs)

	// Create registry
	registry := models.NewRegistry()

	// Parse sessions for each project concurrently
	var wg sync.WaitGroup
	var mu sync.Mutex

	for _, encodedName := range projectDirs {
		wg.Add(1)
		go func(encoded string) {
			defer wg.Done()

			projectDir := filepath.Join(claudeHome, "projects", encoded)

			// Parse all sessions in this project
			sessions, err := ParseProjectSessions(projectDir)
			if err != nil {
				log.Printf("Warning: failed to parse sessions for project %s: %v", encoded, err)
				return
			}

			// Determine project path from first session's cwd
			// This is more reliable than decoding the directory name,
			// because Claude's encoding doesn't preserve dashes vs slashes
			projectPath := DecodeProjectPath(encoded) // fallback
			for _, session := range sessions {
				if session.Cwd != "" {
					projectPath = session.Cwd
					break
				}
			}

			// Set project path for each session
			for _, session := range sessions {
				session.ProjectPath = projectPath
			}

			// Create project
			project := &models.Project{
				Path:        projectPath,
				EncodedName: encoded,
				Sessions:    sessions,
			}

			// Update stats (protected by mutex)
			mu.Lock()
			stats.SessionsFound += len(sessions)
			for _, session := range sessions {
				if session.IsCorrupted {
					stats.CorruptedCount++
				}
				if session.IsBlank {
					stats.BlankCount++
				}
			}
			mu.Unlock()

			// Add project to registry
			registry.AddProject(project)
		}(encodedName)
	}

	wg.Wait()

	stats.ProjectsFound = registry.TotalProjects()

	// Parse global settings
	settingsPath := config.GetSettingsPath(claudeHome)
	settings, err := config.ParseSettings(settingsPath)
	if err != nil {
		log.Printf("Warning: failed to parse settings.json: %v (using defaults)", err)
	}

	// Log discovery statistics
	log.Printf("Discovery complete: %d projects, %d sessions (%d corrupted, %d blank)",
		stats.ProjectsFound, stats.SessionsFound, stats.CorruptedCount, stats.BlankCount)

	return registry, settings, stats, nil
}
