# CLAUDE.md - Technical Documentation for AI Agents

This document provides technical context about the claude-sessions codebase for AI agents (like Claude Code) to understand the architecture, data structures, and conventions when making code changes.

## Project Architecture

### Framework and Pattern

claude-sessions is a **Terminal User Interface (TUI)** application built using the **Bubble Tea** framework from Charm.sh. Bubble Tea implements the **Elm Architecture** pattern, which consists of:

- **Model**: Application state (data structures representing current UI state)
- **Update**: State transitions in response to messages/events (user input, timers, etc.)
- **View**: Rendering function that converts model state to terminal output

This is a pure Go application (not web or GUI) that runs directly in the terminal and leverages Go's standard library for filesystem operations, JSON parsing, and concurrency.

### Core Technology Stack

- **TUI Framework**: Bubble Tea (github.com/charmbracelet/bubbletea v1.3.10)
- **UI Components**: Bubbles (github.com/charmbracelet/bubbles v0.21.0)
- **Styling**: Lipgloss (github.com/charmbracelet/lipgloss v1.1.0)
- **Language**: Go 1.25.4
- **Module Path**: github.com/schovi/claude-sessions

## Package Structure

### internal/models

Contains all data structures representing the domain model. This package has no external dependencies beyond Go standard library.

**Key exports:**
- `Session` struct: Represents a single Claude session with metadata
- `Project` struct: Represents a project with its associated sessions
- `Registry` struct: Central data structure providing fast lookup for projects and sessions
- `Settings` struct: Global Claude configuration from settings.json
- Supporting structs: `Permissions`, `MCPServer`, `StatusLine`

**Purpose**: Pure data layer with no business logic. Provides the foundation for all other packages.

### internal/discovery

Implements session discovery, JSONL parsing, and concurrent processing orchestration.

**Key exports:**
- `ParseSession(filePath string)`: Parses a single session JSONL file
- `ParseProjectSessions(projectDir string)`: Parses all sessions in a project directory
- `DiscoverAllSessions()`: Main entry point that discovers all sessions and builds the registry
- `FindClaudeHome()`: Locates ~/.claude/ directory
- `DecodeProjectPath(encodedName string)`: Decodes project directory names
- `ScanProjectDirectories(claudeHome string)`: Scans ~/.claude/projects/ for project directories

**Purpose**: Business logic layer handling filesystem discovery, JSONL parsing, and concurrent session loading.

### internal/config

Handles Claude settings parsing and default configuration.

**Key exports:**
- `ParseSettings(settingsPath string)`: Reads and parses settings.json
- `DefaultSettings()`: Returns default settings when file doesn't exist
- `GetSettingsPath(claudeHome string)`: Constructs path to settings.json

**Purpose**: Configuration layer separating settings management from core logic.

### internal/tree

Implements hierarchical tree view for navigating project directories with Bubble Tea integration.

**Key exports:**
- `TreeNode` struct: Represents a node in the directory tree hierarchy
- `BuildTree(projects []*Project) *TreeNode`: Constructs tree from flat project paths
- `GetVisibleNodes(root *TreeNode) []*TreeNode`: Returns flattened list of visible nodes based on expand state
- `RenderNode(node *TreeNode, isSelected bool, maxWidth int) string`: Renders single node with styling
- `RenderTree(root *TreeNode, selectedNode *TreeNode, maxWidth int) string`: Renders entire tree
- `TreeModel` struct: Bubble Tea model for interactive tree navigation
- `NewTreeModel(root *TreeNode, width, height int) TreeModel`: Creates new tree model with viewport

**Purpose**: Tree data structures, tree building from flat paths, Lipgloss rendering, and Bubble Tea integration for keyboard navigation.

### Separation of Concerns

- **Models**: Pure data structures (no I/O, no logic)
- **Discovery**: Business logic (parsing, orchestration, concurrency)
- **Config**: Configuration management (settings parsing, defaults)
- **Tree**: UI layer (tree building, rendering, user interaction)

## Key Data Structures

### Session

```go
type Session struct {
    UUID           string        // Session identifier (extracted from filename)
    Title          string        // Session title from summary line
    LeafUUID       string        // Leaf node UUID for session tree
    ProjectPath    string        // Decoded filesystem path to project
    CreatedAt      time.Time     // Timestamp of first message
    LastModifiedAt time.Time     // Timestamp of last message
    MessageCount   int           // Number of actual messages (excludes meta)
    Cwd            string        // Working directory from session context
    GitBranch      string        // Git branch from session metadata
    Version        string        // Claude version
    IsCorrupted    bool          // True if JSONL parsing failed
    IsBlank        bool          // True if session has no messages
    FilePath       string        // Absolute path to JSONL file
}
```

**Purpose**: Represents a single Claude session with all metadata needed for filtering, sorting, and display. Blank detection (MessageCount == 0 or len(lines) <= 1) enables filtering of empty sessions.

### Project

```go
type Project struct {
    Path         string      // Decoded filesystem path (e.g., "/Users/name/project")
    EncodedName  string      // Encoded directory name (e.g., "-Users-name-project")
    SessionCount int         // Total number of sessions
    Sessions     []*Session  // All sessions for this project
}
```

**Purpose**: Groups sessions by project for hierarchical navigation. The `AddSession` method maintains session count automatically.

### Registry

```go
type Registry struct {
    mu               sync.RWMutex           // Protects concurrent access
    projectsByPath   map[string]*Project    // Fast project lookup by path
    sessionsByUUID   map[string]*Session    // Fast session lookup by UUID
    projectsInOrder  []*Project             // Preserves discovery order
}
```

**Purpose**: Central data structure providing fast lookups while maintaining order. Thread-safe using RWMutex for concurrent read access. Indexes all sessions for O(1) UUID lookup.

### Settings

```go
type Settings struct {
    Permissions    Permissions             // Tool access control (allow/deny/ask)
    EnabledPlugins map[string]bool         // Plugin enable/disable state
    MCPServers     []MCPServer             // MCP server configurations
    StatusLine     *StatusLine             // Status line configuration
    Extra          map[string]interface{}  // Catch-all for unknown fields
}
```

**Purpose**: Represents global Claude configuration from ~/.claude/settings.json. Includes MCP server definitions with command, args, and environment variables.

### TreeNode

```go
type TreeNode struct {
    Name         string        // Directory segment name (e.g., "work", "claude-sessions")
    Path         string        // Full cumulative path from root (e.g., "/Users/schovi/work")
    Children     []*TreeNode   // Child nodes in the hierarchy
    Parent       *TreeNode     // Parent node for upward navigation
    IsExpanded   bool          // Expansion state for UI rendering
    SessionCount int           // Number of sessions (leaf nodes or aggregated from children)
    Depth        int           // Depth in tree (0 = root, 1 = first level, etc.)
}
```

**Purpose**: Represents a single node in the directory hierarchy tree. Supports both parent nodes (directories with subdirectories) and leaf nodes (project directories with sessions). The tree structure enables efficient navigation and rendering of the folder hierarchy.

**Key methods:**
- `IsLeaf() bool`: Returns true if node has no children
- `HasSessions() bool`: Returns true if node has associated sessions (SessionCount > 0)
- `ToggleExpanded()`: Toggles the expansion state of the node

### TreeModel

```go
type TreeModel struct {
    root          *TreeNode          // Root of the tree hierarchy
    selectedIndex int                // Index into visibleNodes for current selection
    visibleNodes  []*TreeNode        // Flattened list of visible nodes (based on expand state)
    viewport      viewport.Model     // Bubbles viewport for scrolling
    width         int                // Current terminal width
    height        int                // Current terminal height
    focused       bool               // Focus state for panel switching
}
```

**Purpose**: Bubble Tea model implementing interactive tree navigation. Maintains selection state, handles keyboard input, and manages viewport scrolling to keep selection visible.

**Key methods:**
- `Init() tea.Cmd`: Initializes the model (sets first 2 levels expanded)
- `Update(msg tea.Msg) (TreeModel, tea.Cmd)`: Handles keyboard and window resize events
- `View() string`: Renders the tree with current selection and returns viewport view
- `GetSelectedNode() *TreeNode`: Returns currently selected node for integration with other panels
- `SetFocused(bool)`: Sets focus state for panel switching

## Code Organization Principles

### Go Standard Project Layout

- `internal/`: Application-specific packages (not importable by external projects)
- `go.mod`: Module definition with dependencies
- No `cmd/` directory yet (single binary, main.go will be in root when implemented)
- Test files alongside source: `*_test.go` in same package

### Package Boundaries

- Models are pure data structures with no I/O operations
- Discovery handles all filesystem access and parsing
- Config handles all settings-related operations
- Tree handles UI rendering and user interaction
- Each package has clear, single responsibility

### File Organization

**internal/models:**
- `session.go`, `project.go`, `registry.go`, `settings.go`

**internal/discovery:**
- `parser.go`: JSONL parsing functions
- `orchestrator.go`: Concurrent discovery orchestration
- `paths.go`: Path encoding/decoding and directory scanning

**internal/config:**
- `config.go`: Settings parsing and defaults

**internal/tree:**
- `tree.go`: TreeNode struct and tree building algorithm
- `render.go`: Lipgloss rendering for tree visualization
- `model.go`: Bubble Tea model for interactive navigation
- Test files: `tree_test.go`, `render_test.go`, `model_test.go`

## Tree Building and Rendering

### Tree Building Algorithm

The tree building process converts flat project paths into a hierarchical tree structure:

1. **Initialize root node**: Create empty root node with depth 0
2. **For each project path**:
   - Split path into directory segments using `filepath.Separator`
   - Traverse tree from root, creating nodes for each segment as needed
   - Build parent-child relationships by linking nodes
   - Set session count on leaf node (final segment)
3. **Aggregate session counts**: Recursively sum session counts from leaf nodes up to parents
4. **Return root node**: Fully constructed tree with aggregated counts

**Example:**
```
Input paths:
  - "/Users/schovi/work/claude-sessions" (3 sessions)
  - "/Users/schovi/work/productboard/ai-toolkit" (12 sessions)

Output tree:
  Root
  └── Users
      └── schovi
          └── work (15 sessions total)
              ├── claude-sessions (3 sessions)
              └── productboard (12 sessions total)
                  └── ai-toolkit (12 sessions)
```

**Key functions:**
- `BuildTree(projects []*Project) *TreeNode`: Main entry point
- `insertPath(root, path, sessionCount)`: Inserts single path into tree
- `splitPath(path)`: Splits path into segments
- `findChild(node, name)`: Searches for existing child node
- `aggregateSessionCounts(node)`: Recursively sums session counts

### Visible Node Calculation

Only expanded nodes and their immediate children are rendered:

1. **Start at root node**
2. **Add root to visible list**
3. **If node is expanded**:
   - Recursively add all children to visible list
4. **If node is collapsed**:
   - Skip children (not visible)
5. **Return flattened list**

**Purpose**: Enables efficient O(1) navigation (up/down moves through flat list) while maintaining tree structure.

**Key functions:**
- `GetVisibleNodes(root *TreeNode) []*TreeNode`: Returns flattened visible node list
- `collectVisibleNodes(node, visibleNodes)`: Recursive collection helper

### Tree Rendering with Lipgloss

Rendering produces ANSI-styled output with tree structure characters:

**Lipgloss Styles:**
- `selectedStyle`: Background color (62), bold, foreground (230)
- `folderWithSessionsStyle`: Foreground color (35) for folders with sessions
- `parentOnlyStyle`: Muted color (245) for folders without direct sessions
- `treeCharsStyle`: Muted color (240) for tree structure characters (│, ├, └)
- `badgeStyle`: Orange color (208) for session count badges

**Rendering process:**
1. **Calculate tree structure lines**: Determine indentation and connectors based on node depth and position
2. **Add expand/collapse indicator**: ▶ for collapsed, ▼ for expanded, or empty for leaf nodes
3. **Render folder name**: Apply appropriate style based on node state
4. **Add session count badge**: Format as "[N]" if node has sessions
5. **Truncate if needed**: Handle long names that exceed terminal width
6. **Apply selection styling**: Wrap entire line if node is selected

**Key functions:**
- `RenderNode(node, isSelected, maxWidth) string`: Renders single node with full styling
- `RenderTree(root, selectedNode, maxWidth) string`: Renders all visible nodes
- `RenderTreeLines(node, isLastChild) string`: Generates tree structure characters
- `getAncestors(node) []*TreeNode`: Returns ancestor chain for indentation calculation
- `isLastChildOfParent(node) bool`: Determines if node is last child (└ vs ├)

**Tree structure character logic:**
- For each ancestor level (excluding current node), render `│ ` if ancestor is not last child, otherwise `  `
- For current node, render `└ ` if last child, otherwise `├ `

### Vim-like Keyboard Navigation Pattern

The tree implements vim-style navigation for efficient keyboard-driven interaction:

**Movement keys:**
- `j` or Down: Move selection down (increment selectedIndex)
- `k` or Up: Move selection up (decrement selectedIndex)
- `g`: Jump to top (selectedIndex = 0)
- `G`: Jump to bottom (selectedIndex = len(visibleNodes) - 1)

**Expand/collapse keys:**
- `l` or Right: Expand selected node if collapsed and not a leaf
- `h` or Left: Collapse selected node if expanded, otherwise move to parent
- Enter or Space: Toggle expand/collapse state

**Navigation logic:**
1. **On key press**: Update selectedIndex or modify node expand state
2. **Update visible nodes**: Recalculate visible node list if expand state changed
3. **Ensure selection in bounds**: Clamp selectedIndex to valid range [0, len(visibleNodes)-1]
4. **Auto-scroll viewport**: Ensure selected node is visible within viewport

**Viewport scrolling:**
- If selection above viewport: Set `viewport.YOffset = lineNumber`
- If selection below viewport: Set `viewport.YOffset = lineNumber - viewportHeight + 1`
- On large jumps (g/G): Center selection in viewport when possible

**Key functions:**
- `handleKeyPress(msg tea.KeyMsg) (TreeModel, tea.Cmd)`: Dispatches key events
- `moveSelectionDown()`, `moveSelectionUp()`: Increment/decrement selection
- `expandNode()`, `collapseOrMoveToParent()`, `toggleExpanded()`: Modify expand state
- `jumpToTop()`, `jumpToBottom()`: Jump to extremes
- `ensureSelectionVisible()`: Auto-scroll to keep selection in viewport
- `ensureSelectionInBounds()`: Clamp selection index to valid range

## Discovery and Parsing Patterns

### JSONL File Discovery

Sessions are stored in `~/.claude/projects/[encoded-name]/[uuid].jsonl` format.

**Discovery flow:**
1. Find Claude home directory (`~/.claude/`)
2. Scan `projects/` subdirectory for encoded project names
3. For each project directory, list `.jsonl` files
4. Parse each JSONL file concurrently

### Session Parsing

**JSONL format**: Each line is a complete JSON object representing a message or metadata.

**Parsing strategy:**
1. Read file line-by-line with buffered scanner (1MB buffer for large lines)
2. Validate JSON before unmarshaling to prevent panics
3. Skip invalid lines but continue processing (error recovery)
4. Extract summary line (type: "summary") for title and leafUUID
5. Count messages excluding meta types (summary, file_snapshot, metadata)
6. Extract first/last timestamps for CreatedAt/LastModifiedAt
7. Extract context (cwd, gitBranch, version) from message metadata

**Blank session detection:**
- Session has <= 1 line (no content beyond summary)
- Used for filtering empty/experimental sessions

**Corrupted session detection:**
- File read error or JSON parsing failure
- Session marked corrupted but included in results
- Enables visibility into problematic files

### Path Encoding/Decoding

Claude encodes project paths in directory names using single dash as separator:
- `/Users/schovi/project` → `-Users-schovi-project`
- Existing dashes in names become double dashes: `my-project` → `my--project`

**Decoding algorithm:**
1. Remove leading dash
2. Replace `--` with placeholder (preserves original dashes)
3. Replace `-` with `/` (path separator)
4. Restore placeholder as `-`
5. Prepend `/` for absolute path

## Concurrency Patterns

### Goroutine-Per-Project Pattern

In `DiscoverAllSessions()`, each project directory is processed in a separate goroutine:

```go
for _, encodedName := range projectDirs {
    wg.Add(1)
    go func(encoded string) {
        defer wg.Done()
        // Parse all sessions in this project
        sessions, err := ParseProjectSessions(projectDir)
        // Add to registry (mutex-protected)
        registry.AddProject(project)
    }(encodedName)
}
wg.Wait()
```

**Purpose**: Parallelize project scanning for faster discovery when many projects exist.

### Goroutine-Per-Session Pattern

In `ParseProjectSessions()`, each session file is parsed in a separate goroutine with semaphore:

```go
const maxConcurrent = 10
semaphore := make(chan struct{}, maxConcurrent)

for _, filePath := range sessionFiles {
    wg.Add(1)
    go func(fp string) {
        defer wg.Done()
        semaphore <- struct{}{}        // Acquire semaphore
        defer func() { <-semaphore }() // Release semaphore

        session, err := ParseSession(fp)

        mu.Lock()
        sessions = append(sessions, session)
        mu.Unlock()
    }(filePath)
}
wg.Wait()
```

**Purpose**: Parallelize session parsing while limiting concurrent file reads to prevent resource exhaustion.

### Buffered Channel Semaphore

The `maxConcurrent = 10` limit prevents opening too many files simultaneously:
- Buffered channel acts as semaphore with capacity 10
- Goroutines block on `semaphore <- struct{}{}` when at capacity
- Release via `<-semaphore` allows next goroutine to proceed

**Rationale**: Balance parallelism (speed) with resource constraints (file descriptors, memory).

### Mutex-Protected Shared Data

Registry uses `sync.RWMutex` for thread-safe concurrent access:
- **Write lock** (`mu.Lock()`): When adding projects/sessions
- **Read lock** (`mu.RLock()`): When looking up projects/sessions
- Multiple readers can access simultaneously, but writes are exclusive

Session slices use `sync.Mutex` during concurrent appends:
```go
mu.Lock()
sessions = append(sessions, session)
mu.Unlock()
```

**Rationale**: Prevent data races when multiple goroutines modify shared structures.

### WaitGroup for Coordination

`sync.WaitGroup` coordinates goroutine completion:
```go
wg.Add(1)        // Before launching goroutine
go func() {
    defer wg.Done()  // Always defer to handle panics
    // Work here
}()
wg.Wait()        // Block until all goroutines complete
```

**Pattern**: Always use `defer wg.Done()` to ensure count is decremented even if goroutine panics.

## Error Handling Conventions

### Recoverable vs Fatal Errors

**Recoverable errors** (log warning and continue):
- Individual session parsing failures: `log.Printf("Warning: failed to parse session %s: %v", fp, err)`
- Individual project parsing failures: `log.Printf("Warning: failed to parse sessions for project %s: %v", projectPath, err)`
- Settings parsing failures: Use default settings and log warning
- Invalid JSONL lines: Skip line and continue parsing

**Fatal errors** (return error to caller):
- Claude home directory not found: `ErrClaudeHomeNotFound`
- Unexpected filesystem errors during directory scanning

**Special case - graceful handling**:
- `ErrProjectsNotFound`: Return empty registry with no error (valid initial state)

### Error Wrapping

Use `fmt.Errorf` with `%w` verb for error context:
```go
return nil, fmt.Errorf("failed to find Claude home: %w", err)
```

**Purpose**: Preserve original error while adding context. Enables `errors.Is()` and `errors.As()` checks.

### Error Propagation Strategy

- Parsing errors: Log and continue (don't fail entire discovery)
- I/O errors: Propagate to caller for handling
- Configuration errors: Use defaults and log warning
- Validation errors: Mark item as invalid (IsCorrupted) but include in results

**Rationale**: Maximize visibility into all sessions even when some are problematic.

## Testing Approach

### Test Framework

Use Go's built-in `testing` package:
```go
import "testing"

func TestFunctionName(t *testing.T) {
    // Test implementation
}
```

### Test Organization

- Test files alongside source: `models_test.go`, `parser_test.go`, `orchestrator_test.go`, `tree_test.go`, `render_test.go`, `model_test.go`
- Test naming convention: `Test<FunctionName>` or `Test<StructName>_<MethodName>`
- Each test function tests one specific behavior or edge case

### Unit Tests

Test individual functions with known inputs and expected outputs:
- `TestSessionCreation`: Verify Session struct field access
- `TestProjectAddSession`: Verify session count management
- `TestRegistryOperations`: Verify lookup and totals
- `TestDecodeProjectPath`: Verify path encoding/decoding
- `TestBuildTree`: Verify tree construction from flat paths
- `TestGetVisibleNodes`: Verify visible node calculation
- `TestRenderNode`: Verify node rendering with styling
- `TestTreeModelNavigation`: Verify keyboard navigation

### Integration Tests

Test full discovery pipeline with temporary test data:
- Create temporary directories with sample JSONL files
- Run discovery process
- Verify expected sessions are found and parsed correctly
- Clean up temporary directories

### Mock Data

Use temporary directories and sample JSONL for reproducible tests:
```go
tmpDir := t.TempDir() // Automatically cleaned up
// Create sample JSONL files
// Run parsing functions
// Assert results
```

### Running Tests

```bash
go test ./...                    # All packages
go test ./internal/models        # Specific package
go test ./internal/tree          # Tree package
go test -v ./...                 # Verbose output
go test -cover ./...             # Coverage report
```

## Cross-References to Standards and Specs

### Product Documentation

- **Mission and Vision**: [agent-os/product/mission.md](agent-os/product/mission.md)
  - Target users: multi-project developers and Claude Code power users
  - Key pain points: session management chaos, lack of visibility

- **Technology Stack**: [agent-os/product/tech-stack.md](agent-os/product/tech-stack.md)
  - Detailed rationale for Bubble Tea, Bubbles, Lipgloss
  - Dependency philosophy: minimal external deps, leverage Go standard library

- **Roadmap**: [agent-os/product/roadmap.md](agent-os/product/roadmap.md)
  - Feature priorities: discovery → tree view → filtering → cleanup
  - MVP scope and post-MVP enhancements

### Feature Specifications

- **Session Discovery and Parsing**: [agent-os/specs/session-discovery-parsing/](agent-os/specs/session-discovery-parsing/)
  - Foundational feature implementing core discovery logic
  - Detailed requirements for JSONL parsing and concurrency patterns
  - Reference implementation for future features

- **Folder Tree View**: [agent-os/specs/folder-tree-view/](agent-os/specs/folder-tree-view/)
  - Tree data structure and building algorithm
  - Lipgloss rendering and visual styling
  - Bubble Tea integration for interactive navigation
  - Vim-like keyboard navigation pattern

### Coding Standards

- **Global Conventions**: [agent-os/standards/global/conventions.md](agent-os/standards/global/conventions.md)
  - Consistent project structure and documentation requirements
  - Version control best practices and code review process

- **Error Handling**: [agent-os/standards/global/error-handling.md](agent-os/standards/global/error-handling.md)
  - Error wrapping conventions with fmt.Errorf and %w
  - Distinction between recoverable and fatal errors

- **Testing**: [agent-os/standards/testing/test-writing.md](agent-os/standards/testing/test-writing.md)
  - Unit and integration test requirements
  - Test naming conventions and organization patterns

## Development Workflow

### Adding New Features

1. Review [agent-os/product/roadmap.md](agent-os/product/roadmap.md) for feature priorities
2. Check [agent-os/specs/](agent-os/specs/) for existing feature specifications
3. Follow package organization principles (models → discovery → config → tree pattern)
4. Write tests alongside implementation
5. Use existing concurrency patterns for new concurrent code
6. Follow error handling conventions (recoverable vs fatal)
7. Update this CLAUDE.md if adding new packages or architectural patterns

### Modifying Existing Code

1. Understand current architecture from this document
2. Review relevant feature spec in [agent-os/specs/](agent-os/specs/)
3. Follow existing code patterns and conventions
4. Maintain backward compatibility with data structures
5. Add tests for new behavior or edge cases
6. Update documentation if behavior changes significantly

### Code Review Checklist

- Follows Go standard project layout
- Uses appropriate concurrency patterns (semaphore, mutex, waitgroup)
- Implements proper error handling (recoverable vs fatal)
- Includes unit tests for new functionality
- No breaking changes to public APIs (Session, Project, Registry, TreeNode)
- Consistent with existing code style and conventions

## Notes for AI Agents

When making code changes to claude-sessions:

1. **Preserve data structure compatibility**: Session, Project, Registry, and TreeNode are core types used throughout the codebase
2. **Use existing concurrency patterns**: Follow semaphore + mutex pattern in orchestrator.go
3. **Handle errors appropriately**: Parsing errors are recoverable, filesystem errors may be fatal
4. **Add tests for new code**: Follow existing test patterns in *_test.go files
5. **Update this document**: If adding new packages, patterns, or architectural concepts
6. **Check specs first**: Review [agent-os/specs/](agent-os/specs/) for feature requirements before implementation
7. **Maintain separation**: Keep models pure, put logic in discovery, settings in config, UI in tree
8. **Follow Bubble Tea patterns**: Use Model-Update-View for interactive components
9. **Use Lipgloss for styling**: Define reusable styles for consistent visual appearance
10. **Test tree rendering**: Verify ANSI codes are generated correctly in tests

## Future Architecture Considerations

### TUI Implementation (Partially Implemented)

The TUI uses Bubble Tea's Model-Update-View pattern:
- TreeModel implements interactive tree navigation with keyboard controls
- Uses Bubbles viewport component for scrolling support
- Lipgloss provides styling for tree structure and selection highlighting

**Implemented components:**
- Tree component with vim-like navigation (j/k/h/l, g/G, Enter/Space)
- Viewport component for scrollable tree display
- Custom styling with Lipgloss for colors and tree structure

**Planned components:**
- List component (from Bubbles) for session display
- Main layout integrating tree, session list, and detail panels
- Tab-based panel switching

### Main Entry Point (Not Yet Implemented)

`main.go` in project root will:
1. Call `discovery.DiscoverAllSessions()` to load data
2. Build tree using `tree.BuildTree(registry.GetProjects())`
3. Initialize TreeModel and other panel models
4. Create main layout model combining all panels
5. Start Bubble Tea program with initial model
6. Handle cleanup on exit

This architecture document will be updated as more TUI components are implemented.
