# Task Breakdown: Session Discovery & Parsing

## Overview
**Complexity:** Medium
**Total Tasks:** 15 grouped into 4 task groups
**Dependencies:** None (foundation feature)

This is the foundational feature that all other features depend on. It establishes the data layer for discovering Claude session files, parsing metadata, and building in-memory data structures.

## Task List

### Task Group 1: Project Setup & Core Data Structures
**Complexity:** Low
**Dependencies:** None

- [x] 1.0 Set up Go project structure and data models
  - [x] 1.1 Initialize Go module for claude-sessions
    - Create `go.mod` with Go 1.21+ requirement
    - Add initial dependencies: bubble-tea, lipgloss, bubbles
  - [x] 1.2 Create package structure
    - Create `internal/discovery/` package for session discovery logic
    - Create `internal/models/` package for data structures
    - Create `internal/config/` package for settings parsing
  - [x] 1.3 Define core data structures
    - Create `Session` struct with fields: UUID, title, leafUuid, projectPath, createdAt, lastModifiedAt, messageCount, cwd, gitBranch, version, isCorrupted, isBlank, filePath
    - Create `Project` struct with fields: path, encodedName, sessionCount, sessions []*Session
    - Create `Settings` struct with fields: permissions map, enabledPlugins map, mcpServers, statusLine
    - Create `Registry` struct to hold global project and session mappings
  - [x] 1.4 Write 2-4 focused tests for data structures
    - Test Session struct creation and field access
    - Test Project struct session management
    - Do NOT test exhaustive validation or edge cases

**Acceptance Criteria:**
- Go module initialized with proper dependencies
- Package structure follows Go conventions
- Core structs defined with appropriate types
- Basic struct tests pass

---

### Task Group 2: Claude Home Discovery & Path Decoding
**Complexity:** Low
**Dependencies:** Task Group 1

- [x] 2.0 Implement Claude directory discovery
  - [x] 2.1 Write 2-4 focused tests for directory discovery
    - Test finding Claude home directory
    - Test decoding project directory names
    - Skip exhaustive testing of all path edge cases
  - [x] 2.2 Create directory discovery functions
    - Implement `FindClaudeHome()` using `os.UserHomeDir()` + `~/.claude/`
    - Handle missing directory gracefully (return error, not panic)
  - [x] 2.3 Implement project path decoding
    - Create `DecodeProjectPath(encodedName string) string` function
    - Convert `-Users-schovi-project` format to `/Users/schovi/project`
    - Handle edge cases: leading dashes, multiple consecutive dashes
  - [x] 2.4 Create project directory scanner
    - Implement `ScanProjectDirectories(claudeHome string) ([]string, error)`
    - Use `os.ReadDir()` to list directories in `~/.claude/projects/`
    - Filter out non-directory entries
    - Return list of encoded project directory names
  - [x] 2.5 Ensure directory discovery tests pass
    - Run ONLY the 2-4 tests written in 2.1
    - Verify directory scanning works on test fixtures

**Acceptance Criteria:**
- Claude home directory located correctly across platforms
- Project directories discovered and listed
- Directory name decoding works correctly
- Tests pass for critical discovery operations

---

### Task Group 3: JSONL Parsing & Session Metadata Extraction
**Complexity:** Medium
**Dependencies:** Task Groups 1, 2

- [x] 3.0 Implement session file parsing
  - [x] 3.1 Write 4-6 focused tests for JSONL parsing
    - Test parsing valid session file
    - Test extracting session metadata (title, timestamps, message count)
    - Test handling malformed JSON
    - Test identifying blank sessions
    - Skip exhaustive edge case testing
  - [x] 3.2 Create JSONL reader
    - Implement `ReadJSONL(filePath string) ([]map[string]interface{}, error)`
    - Use `bufio.Scanner` to read line by line
    - Parse each line with `json.Unmarshal()`
    - Handle malformed lines gracefully (log warning, continue)
  - [x] 3.3 Extract session summary
    - Implement `ExtractSummary(lines []map[string]interface{}) (title, leafUuid string, err error)`
    - Find line with `type: "summary"`
    - Extract `summary` and `leafUuid` fields
    - Handle missing summary line (blank session)
  - [x] 3.4 Extract timestamps and message count
    - Implement `ExtractMetadata(lines []map[string]interface{}) (createdAt, lastModifiedAt time.Time, messageCount int)`
    - Parse first message timestamp as createdAt
    - Parse last message timestamp as lastModifiedAt
    - Count messages excluding meta messages and file snapshots
  - [x] 3.5 Extract context information
    - Implement `ExtractContext(lines []map[string]interface{}) (cwd, gitBranch, version string)`
    - Find working directory from message metadata
    - Extract git branch if available
    - Identify Claude version from version field
  - [x] 3.6 Create session parser orchestrator
    - Implement `ParseSession(filePath string) (*Session, error)`
    - Coordinate all parsing steps
    - Extract UUID from filename
    - Mark session as corrupted on parsing errors
    - Mark session as blank if minimal content
  - [x] 3.7 Ensure session parsing tests pass
    - Run ONLY the 4-6 tests written in 3.1
    - Verify metadata extraction works correctly

**Acceptance Criteria:**
- JSONL files parsed correctly line by line
- Session metadata extracted accurately
- Blank and corrupted sessions identified
- Timestamps parsed and stored as time.Time
- Tests pass for critical parsing operations

---

### Task Group 4: Settings Parsing, Registry & Discovery Orchestration
**Complexity:** Medium
**Dependencies:** Task Groups 1, 2, 3

- [x] 4.0 Complete settings parsing and build discovery system
  - [x] 4.1 Write 3-5 focused tests for settings and registry
    - Test parsing settings.json
    - Test registry session lookup
    - Test concurrent session parsing
    - Skip exhaustive concurrency edge cases
  - [x] 4.2 Implement settings parser
    - Create `ParseSettings(settingsPath string) (*Settings, error)`
    - Parse permissions object (allow, deny, ask arrays)
    - Parse enabledPlugins map
    - Parse MCP servers and statusLine config
    - Handle missing settings.json with defaults
  - [x] 4.3 Create registry for session lookup
    - Implement `Registry.AddProject(project *Project)`
    - Implement `Registry.GetProjectByPath(path string) *Project`
    - Implement `Registry.GetSessionByUUID(uuid string) *Session`
    - Use maps for O(1) lookup performance
  - [x] 4.4 Implement concurrent session parsing
    - Create `ParseProjectSessions(projectDir string) ([]*Session, error)`
    - Use goroutines with `sync.WaitGroup` to parse sessions in parallel
    - Use buffered channel to limit concurrent file reads (e.g., 10 at a time)
    - Protect shared session slice with `sync.Mutex`
  - [x] 4.5 Build discovery orchestrator
    - Implement `DiscoverAllSessions() (*Registry, *Settings, error)`
    - Find Claude home directory
    - Scan project directories
    - Parse sessions for each project concurrently
    - Parse global settings
    - Build and return populated registry
    - Log discovery statistics (projects found, sessions found, corrupted count)
  - [x] 4.6 Add error handling and logging
    - Return structured errors with context (file path, operation)
    - Log warnings for non-fatal errors (skip file and continue)
    - Return summary statistics in success case
  - [x] 4.7 Ensure registry and discovery tests pass
    - Run ONLY the 3-5 tests written in 4.1
    - Verify concurrent parsing works correctly
    - Verify registry lookups work

**Acceptance Criteria:**
- Settings.json parsed correctly with defaults for missing values
- Registry provides fast session and project lookups
- Concurrent parsing improves performance for multiple sessions
- Discovery orchestrator successfully discovers all sessions
- Appropriate error handling and logging in place
- Tests pass for critical registry and discovery operations

---

## Testing Strategy

This feature follows a minimal testing approach during development:
- **Task Groups 1-4:** Each writes 2-6 focused tests (approximately 11-19 tests total)
- **Focus:** Critical parsing logic, data structure integrity, concurrent operations
- **Defer:** Exhaustive edge cases, performance benchmarks, integration tests

## Execution Order

Recommended implementation sequence:
1. **Task Group 1:** Project setup and data structures (foundation)
2. **Task Group 2:** Directory discovery and path decoding (find sessions)
3. **Task Group 3:** JSONL parsing and metadata extraction (core parsing logic)
4. **Task Group 4:** Settings, registry, and orchestration (tie everything together)

## Notes

- This is a pure Go backend feature with no UI components
- Focus on clean separation between parsing logic and data structures
- Use Go standard library extensively (os, filepath, bufio, encoding/json, time)
- Implement concurrent parsing for performance with large session counts
- All file operations should be read-only
- Handle missing or malformed files gracefully without crashing
