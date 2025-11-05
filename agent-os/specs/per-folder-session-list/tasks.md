# Task Breakdown: Per-Folder Session List

## Overview
**Complexity:** Low
**Total Tasks:** 9 grouped into 2 task groups
**Dependencies:** Session Discovery & Parsing, Folder Hierarchy Tree View

This feature displays sessions for the selected folder in a scrollable list with metadata and keyboard navigation using Bubble Tea's list component.

## Task List

### Task Group 1: Session List Data & Formatting
**Complexity:** Low
**Dependencies:** Session Discovery, Tree View

- [ ] 1.0 Implement session filtering and formatting
  - [ ] 1.1 Write 2-4 focused tests for session list
    - Test filtering sessions by project path
    - Test sorting sessions by last modified
    - Test session metadata formatting
    - Skip exhaustive formatting edge cases
  - [ ] 1.2 Create session filtering function
    - Implement `GetSessionsForProject(projectPath string, registry *Registry) []*Session`
    - Filter sessions matching selected project path
    - Return empty slice for projects with no sessions
  - [ ] 1.3 Implement session sorting
    - Sort sessions by lastModifiedAt descending (most recent first)
    - Use `sort.Slice` with timestamp comparator
    - Handle sessions with missing timestamps (sort to end)
  - [ ] 1.4 Create relative timestamp formatter
    - Implement `FormatRelativeTime(t time.Time) string`
    - Return "X minutes ago", "X hours ago", "X days ago" format
    - Fall back to absolute date for sessions older than 30 days
    - Use `time.Since()` for calculations
  - [ ] 1.5 Implement session item structure
    - Define `SessionListItem` implementing `list.Item` interface
    - Store reference to Session struct
    - Implement `FilterValue() string` method (return title)
    - Implement `Title() string` and `Description() string` methods
  - [ ] 1.6 Ensure session list tests pass
    - Run ONLY the 2-4 tests written in 1.1
    - Verify filtering and sorting work correctly

**Acceptance Criteria:**
- Sessions filtered by project path correctly
- Sessions sorted by last modified time
- Relative timestamps formatted properly
- SessionListItem implements list.Item interface
- Tests pass for critical list operations

---

### Task Group 2: List Rendering & Bubble Tea Integration
**Complexity:** Low
**Dependencies:** Task Group 1

- [ ] 2.0 Build interactive session list component
  - [ ] 2.1 Write 2-4 focused tests for list interaction
    - Test keyboard navigation
    - Test selection tracking
    - Test list updates when folder changes
    - Skip exhaustive interaction testing
  - [ ] 2.2 Create custom list delegate for session items
    - Implement `list.ItemDelegate` interface
    - Define `Render()` method for custom session item display
    - Show session title, relative timestamp, message count icon
    - Display git branch if available (subtle color)
    - Show status badges (blank, corrupted)
    - Apply color coding based on session age (green < 24h, yellow < 7d, gray > 7d)
  - [ ] 2.3 Create session list Bubble Tea model
    - Define `SessionListModel` struct with fields: list list.Model, sessions []*Session, selectedProjectPath string, width, height int, focused bool
    - Implement `Init() tea.Cmd` method
    - Set up list with custom delegate and styling
  - [ ] 2.4 Implement Update method for key handling
    - Handle j/Down: move selection down (delegate to list)
    - Handle k/Up: move selection up (delegate to list)
    - Handle Enter: select session for detail view
    - Handle g/G: jump to top/bottom
    - Handle Tab: switch focus to other panels
    - Update list when selectedProjectPath changes
  - [ ] 2.5 Implement View method
    - Render list header with project path and session count
    - Show "X of Y sessions" when filters active (future)
    - Render list using `list.View()`
    - Display empty state message when no sessions
    - Show keyboard shortcuts hint at bottom when focused
  - [ ] 2.6 Handle list updates on folder selection change
    - Listen for custom message indicating tree selection changed
    - Filter sessions for new project path
    - Update list items
    - Reset selection to first item
    - Refresh view
  - [ ] 2.7 Implement viewport and scrolling
    - Configure list height based on terminal size
    - Let `bubbles/list` handle scrolling automatically
    - Ensure selected item stays visible
    - Show scroll indicators via list styling
  - [ ] 2.8 Handle window resize
    - Listen for `tea.WindowSizeMsg`
    - Update model width and height
    - Resize list component
    - Adjust item truncation widths
  - [ ] 2.9 Ensure list interaction tests pass
    - Run ONLY the 2-4 tests written in 2.1
    - Verify navigation and updates work

**Acceptance Criteria:**
- Custom delegate renders session items with proper formatting
- List updates when folder selection changes in tree
- Keyboard navigation works correctly
- Empty state displayed when no sessions
- Selection tracking works properly
- Window resize handled gracefully
- Tests pass for list interactions

---

### Task Group 3: Update Project Documentation
**Complexity:** Low
**Dependencies:** Task Groups 1, 2

- [ ] 3.0 Update README.md and CLAUDE.md with session list feature
  - [ ] 3.1 Update README.md
    - Add "Session List View" to features list with description
    - Add keyboard shortcuts for list navigation (j/k, g/G, Enter)
    - Explain session metadata display (timestamps, message count, git branch)
  - [ ] 3.2 Update CLAUDE.md
    - Document SessionListItem structure and list.Item implementation
    - Document session filtering and sorting logic
    - Document custom delegate pattern for Bubble Tea list
    - Add internal/sessionlist package to package structure section

**Acceptance Criteria:**
- README.md features list includes session list view
- CLAUDE.md documents session list architecture
- Documentation accurately reflects implemented functionality

---

## Testing Strategy

This feature follows a minimal testing approach:
- **Task Groups 1-2:** Each writes 2-4 focused tests (approximately 4-8 tests total)
- **Focus:** Session filtering, sorting, list navigation
- **Defer:** Complex interactions, edge cases, visual refinements

## Execution Order

Recommended implementation sequence:
1. **Task Group 1:** Session filtering and formatting (data layer)
2. **Task Group 2:** List rendering and Bubble Tea integration (UI layer)

## Integration Points

- **Session Discovery:** Uses `Session` structs and `Registry` from discovery layer
- **Tree View:** Receives selected project path from tree model
- **Session Filtering:** Will integrate with filtering feature to apply filters
- **Main Layout:** Session list occupies center panel of TUI

## Notes

- Use `bubbles/list` component for built-in functionality
- Implement custom delegate for session-specific rendering
- List automatically handles scrolling and pagination
- Color coding helps users identify session age at a glance
- Empty state prevents confusion when no sessions exist
- Preserve selection when possible during updates
