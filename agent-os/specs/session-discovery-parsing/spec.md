# Specification: Claude Session Discovery & Parsing

## Goal
Build foundational data layer to discover and parse Claude session files across the filesystem, extracting metadata and building in-memory structures for all sessions and project configurations.

## User Stories
- As a developer, I want the application to automatically find all my Claude sessions so that I don't have to manually specify paths
- As a power user, I want session metadata extracted from files so that I can see conversation details without opening each session

## Specific Requirements

**Discover Claude home directory and projects**
- Locate `~/.claude/` directory as the primary Claude home
- Scan `~/.claude/projects/` subdirectories which contain session files organized by project path
- Handle directory naming convention where project paths are encoded (e.g., `-Users-schovi-productboard-ai-toolkit`)
- Decode directory names back to actual filesystem paths for display
- Build map of project path to sessions directory

**Parse session JSONL files**
- Read `.jsonl` files from each project directory in `~/.claude/projects/`
- Parse JSONL format where each line is a separate JSON object representing a message or event
- Extract session UUID from filename (e.g., `08ba9ed1-4a13-4885-8663-69a8f5bca2cc.jsonl`)
- Identify session summary from `type: "summary"` line which contains title and leafUuid
- Count total messages/events in session by counting lines
- Extract timestamps from message objects to determine session age and last activity
- Handle malformed JSON gracefully and mark sessions as corrupted
- Identify blank sessions (only summary line or minimal content)

**Extract session metadata**
- Parse session title from summary object's `summary` field
- Extract session UUID and leafUuid for identification
- Determine creation timestamp from first message's timestamp field
- Determine last modified timestamp from last message's timestamp field
- Calculate message count excluding meta messages and file history snapshots
- Extract working directory (cwd) from message objects to understand session context
- Extract git branch information from message metadata when available
- Identify Claude version from message version field

**Parse global Claude settings**
- Read `~/.claude/settings.json` for global configuration
- Parse permissions (allow, deny, ask lists) for tool access control
- Extract enabled plugins list with their IDs and enabled state
- Read MCP server configurations from settings
- Parse status line configuration if present
- Handle missing or malformed settings.json gracefully with defaults

**Build in-memory data structures**
- Create Session struct containing: UUID, title, leafUuid, projectPath, createdAt, lastModifiedAt, messageCount, cwd, gitBranch, version, isCorrupted, isBlank
- Create Project struct containing: path, encodedName, sessionCount, sessions list
- Create Settings struct containing: permissions map, enabledPlugins map, mcpServers list, statusLine config
- Maintain global registry mapping project paths to Project instances
- Provide efficient lookup by session UUID across all projects
- Cache parsed data to avoid re-parsing on navigation

**Handle edge cases and validation**
- Gracefully handle missing `~/.claude` directory (fresh installation)
- Skip non-directory entries in projects folder
- Validate JSONL format and skip corrupted files with clear error logging
- Handle empty project directories
- Support concurrent reading of multiple session files for performance
- Detect and handle file permission issues
- Manage memory efficiently for large session collections (100+ sessions)

**Error handling and logging**
- Log discovery progress for debugging (directories scanned, files found)
- Report parsing errors with file paths and line numbers
- Distinguish between recoverable errors (skip file) and fatal errors (stop discovery)
- Provide summary statistics after discovery (total sessions found, corrupted count, projects count)
- Return structured error types for UI to display helpful messages

## Visual Design
No visual assets for this backend/data layer feature.

## Existing Code to Leverage

**Go standard library for filesystem operations**
- Use `os.UserHomeDir()` to locate user home directory reliably across platforms
- Use `filepath.Walk()` or `os.ReadDir()` to traverse project directories
- Use `os.Stat()` to check file existence and get modification times
- Use `filepath.Join()` for cross-platform path construction
- Use `bufio.Scanner` to read JSONL files line by line efficiently

**Go encoding/json for parsing**
- Use `json.Unmarshal()` to parse each JSONL line into Go structs
- Define struct tags for JSON field mapping
- Handle unknown fields gracefully with `json.RawMessage` for extensibility
- Use `json.Valid()` to pre-validate JSON before unmarshaling

**Go time package for timestamp handling**
- Parse ISO 8601 timestamps from session messages using `time.Parse()`
- Calculate session age with `time.Since()` for filtering logic
- Store timestamps as `time.Time` for type safety and easy comparison

**Go sort package for session ordering**
- Implement `sort.Interface` on session slices for sorting by last modified
- Use `sort.Slice()` with custom comparator for flexible sorting

**Concurrent processing patterns**
- Use goroutines with `sync.WaitGroup` to parse multiple sessions in parallel
- Protect shared data structures with `sync.Mutex` when building registry
- Use buffered channels to limit concurrent file reads and avoid resource exhaustion

## Out of Scope
- Watching filesystem for real-time session updates (initial scan only)
- Modifying or creating session files (read-only operations)
- Parsing actual conversation content beyond metadata
- Project-specific `.claude/config.json` files (focus on global settings only)
- Session-env directory parsing (environment snapshots not needed for MVP)
- File history snapshots detailed parsing
- Integrating with Claude API or external services
- Caching parsed data to disk (in-memory only for MVP)
- Configuration for custom Claude home directory paths
- Advanced session analytics or statistics beyond basic metadata
