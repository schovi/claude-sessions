package discovery

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/schovi/claude-sessions/internal/models"
)

var (
	ErrNoSummary        = errors.New("no summary found in session")
	ErrInvalidTimestamp = errors.New("invalid timestamp format")
)

// ReadJSONL reads a JSONL file line by line and returns parsed JSON objects
func ReadJSONL(filePath string) ([]map[string]interface{}, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []map[string]interface{}
	scanner := bufio.NewScanner(file)

	// Increase buffer size for large lines
	const maxCapacity = 1024 * 1024 // 1MB
	buf := make([]byte, maxCapacity)
	scanner.Buffer(buf, maxCapacity)

	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Bytes()

		// Skip empty lines
		if len(line) == 0 {
			continue
		}

		// Validate JSON before unmarshaling
		if !json.Valid(line) {
			// Log warning but continue
			continue
		}

		var obj map[string]interface{}
		if err := json.Unmarshal(line, &obj); err != nil {
			// Log warning but continue
			continue
		}

		lines = append(lines, obj)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return lines, nil
}

// ExtractSummary finds and extracts the session summary from JSONL lines
func ExtractSummary(lines []map[string]interface{}) (title, leafUUID string, err error) {
	for _, line := range lines {
		// Check if this is a summary line
		if typeVal, ok := line["type"].(string); ok && typeVal == "summary" {
			// Extract title from summary field
			if summaryVal, ok := line["summary"].(string); ok {
				title = summaryVal
			}

			// Extract leafUuid
			if leafVal, ok := line["leafUuid"].(string); ok {
				leafUUID = leafVal
			}

			return title, leafUUID, nil
		}
	}

	return "", "", ErrNoSummary
}

// ExtractMetadata extracts timestamps and message count from JSONL lines
func ExtractMetadata(lines []map[string]interface{}) (createdAt, lastModifiedAt time.Time, messageCount int) {
	var firstTimestamp, lastTimestamp time.Time
	count := 0

	for _, line := range lines {
		// Count actual messages (exclude meta messages and file snapshots)
		if typeVal, ok := line["type"].(string); ok {
			// Skip meta types
			if typeVal == "summary" || typeVal == "file_snapshot" || typeVal == "metadata" {
				continue
			}
		}

		count++

		// Extract timestamp
		if tsVal, ok := line["timestamp"].(string); ok {
			ts, err := time.Parse(time.RFC3339, tsVal)
			if err == nil {
				if firstTimestamp.IsZero() {
					firstTimestamp = ts
				}
				lastTimestamp = ts
			}
		}
	}

	return firstTimestamp, lastTimestamp, count
}

// ExtractContext extracts working directory, git branch, and version from JSONL lines
func ExtractContext(lines []map[string]interface{}) (cwd, gitBranch, version string) {
	for _, line := range lines {
		// Extract cwd from message metadata
		if cwdVal, ok := line["cwd"].(string); ok && cwd == "" {
			cwd = cwdVal
		}

		// Extract git branch from metadata
		if metadata, ok := line["metadata"].(map[string]interface{}); ok {
			if branch, ok := metadata["gitBranch"].(string); ok && gitBranch == "" {
				gitBranch = branch
			}
		}

		// Extract version
		if versionVal, ok := line["version"].(string); ok && version == "" {
			version = versionVal
		}
	}

	return cwd, gitBranch, version
}

// ParseSession parses a complete session JSONL file and returns a Session struct
func ParseSession(filePath string) (*models.Session, error) {
	// Extract UUID from filename
	filename := filepath.Base(filePath)
	uuid := strings.TrimSuffix(filename, ".jsonl")

	// Read JSONL file
	lines, err := ReadJSONL(filePath)
	if err != nil {
		return &models.Session{
			UUID:        uuid,
			FilePath:    filePath,
			IsCorrupted: true,
		}, err
	}

	// Check if blank session (no content or only summary)
	if len(lines) <= 1 {
		return &models.Session{
			UUID:     uuid,
			FilePath: filePath,
			IsBlank:  true,
		}, nil
	}

	// Extract summary
	title, leafUUID, err := ExtractSummary(lines)
	if err != nil {
		// No summary is okay, use filename as title
		title = uuid
		leafUUID = ""
	}

	// Extract metadata
	createdAt, lastModifiedAt, messageCount := ExtractMetadata(lines)

	// Extract context
	cwd, gitBranch, version := ExtractContext(lines)

	session := &models.Session{
		UUID:           uuid,
		Title:          title,
		LeafUUID:       leafUUID,
		CreatedAt:      createdAt,
		LastModifiedAt: lastModifiedAt,
		MessageCount:   messageCount,
		Cwd:            cwd,
		GitBranch:      gitBranch,
		Version:        version,
		IsCorrupted:    false,
		IsBlank:        false,
		FilePath:       filePath,
	}

	return session, nil
}
