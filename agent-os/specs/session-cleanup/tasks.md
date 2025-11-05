# Task Breakdown: Session Cleanup Operations

## Overview
**Complexity:** High
**Total Tasks:** 14 grouped into 4 task groups
**Dependencies:** Session Discovery, Session List, Session Filtering

This feature enables safe deletion of sessions with confirmation dialogs, bulk operations, trash/archive system, and safeguards against deleting active sessions.

## Task List

### Task Group 1: Trash System & Safe Deletion
**Complexity:** Medium
**Dependencies:** Session Discovery (for Session structs)

- [ ] 1.0 Implement trash system for safe deletion
  - [ ] 1.1 Write 2-4 focused tests for trash operations
    - Test moving session to trash
    - Test trash directory creation
    - Test filename conflict handling
    - Skip exhaustive edge case testing
  - [ ] 1.2 Create trash directory structure
    - Implement `GetTrashDirectory() string` returning `~/.claude/trash/`
    - Create trash directory if it doesn't exist using `os.MkdirAll()`
    - Maintain project directory structure in trash
  - [ ] 1.3 Implement move to trash function
    - Create `MoveToTrash(session *Session) error`
    - Construct trash path preserving project directory structure
    - Add timestamp suffix to filename to prevent conflicts (e.g., `session-uuid-2024-01-15T10-30-00.jsonl`)
    - Use `os.Rename()` to move file atomically
    - Handle cross-device moves (copy + delete if rename fails)
    - Return error on failure
  - [ ] 1.4 Create trash cleanup utility
    - Implement `CleanOldTrash(daysThreshold int) (int, error)`
    - Scan trash directory for files older than threshold (default 30 days)
    - Use `os.Stat()` to get file modification time
    - Delete old files with `os.Remove()`
    - Return count of deleted files and any errors
    - Log cleanup operations
  - [ ] 1.5 Ensure trash system tests pass
    - Run ONLY the 2-4 tests written in 1.1
    - Verify moving to trash works correctly

**Acceptance Criteria:**
- Trash directory created automatically
- Sessions moved to trash preserving directory structure
- Timestamp suffix prevents filename conflicts
- Cross-device moves handled correctly
- Old trash cleanup works
- Tests pass for trash operations

---

### Task Group 2: Confirmation Dialogs & UI
**Complexity:** Medium
**Dependencies:** Task Group 1

- [ ] 2.0 Build confirmation dialog system
  - [ ] 2.1 Write 2-3 focused tests for dialog logic
    - Test dialog state management
    - Test confirmation/cancellation handling
    - Skip exhaustive UI testing
  - [ ] 2.2 Define dialog types and models
    - Create `DialogType` enum: SingleDelete, BulkDelete, PermanentDelete
    - Create `DialogModel` struct with fields: dialogType DialogType, sessions []*Session, isVisible bool, selectedOption int
    - Implement `Show(type DialogType, sessions []*Session)`
    - Implement `Hide()`
  - [ ] 2.3 Create Lipgloss styles for dialogs
    - Define modal overlay style (border, shadow, centered)
    - Define title style (bold, warning color for destructive actions)
    - Define session list style for bulk operations
    - Define button styles (Yes/No with keyboard shortcuts)
    - Define warning icon and message style
  - [ ] 2.4 Implement single deletion dialog renderer
    - Create `RenderSingleDeleteDialog(session *Session) string`
    - Display session title prominently
    - Show last modified time and message count
    - Add warning if session recently modified (< 24 hours)
    - Display trash information message
    - Show [Y]es/[N]o buttons with keyboard shortcuts
  - [ ] 2.5 Implement bulk deletion dialog renderer
    - Create `RenderBulkDeleteDialog(sessions []*Session) string`
    - Display count of sessions to delete
    - List up to 5 session titles (with "and X more..." if > 5)
    - Show warning message about bulk operation
    - Display [Y]es/[N]o buttons
  - [ ] 2.6 Integrate dialog into main model
    - Add `dialog *DialogModel` field to main application model
    - Handle dialog key messages in Update (y/n/Esc)
    - Overlay dialog on top of main view in View method
    - Block other key inputs when dialog visible
  - [ ] 2.7 Ensure dialog tests pass
    - Run ONLY the 2-3 tests written in 2.1
    - Verify dialog display and handling work

**Acceptance Criteria:**
- Dialogs display session information clearly
- Warning colors highlight destructive actions
- Recent session modifications trigger extra warnings
- Dialog overlays main UI correctly
- Confirmation and cancellation work correctly
- Tests pass for dialog logic

---

### Task Group 3: Single & Bulk Deletion Operations
**Complexity:** Medium
**Dependencies:** Task Groups 1, 2

- [ ] 3.0 Implement deletion operations
  - [ ] 3.1 Write 3-5 focused tests for deletion operations
    - Test single session deletion
    - Test bulk deletion
    - Test registry update after deletion
    - Test error handling
    - Skip exhaustive edge case testing
  - [ ] 3.2 Implement session marking for bulk operations
    - Add `markedSessions map[string]bool` to session list model (key: session UUID)
    - Handle Space key to toggle mark on selected session
    - Display checkbox or highlight on marked sessions
    - Add "X marked" indicator to list header
  - [ ] 3.3 Implement single deletion handler
    - Handle 'd' key on selected session
    - Show single deletion confirmation dialog
    - On confirmation, call `MoveToTrash(session)`
    - Update registry: remove from Project.sessions
    - Update UI: remove from visible list, adjust selection
    - Show success toast message
    - Handle errors with error message display
  - [ ] 3.4 Implement bulk deletion handler
    - Handle 'D' (Shift+d) key when sessions are marked
    - Show bulk deletion confirmation dialog
    - On confirmation, iterate marked sessions
    - Call `MoveToTrash()` for each session sequentially
    - Track successes and failures
    - Update registry and UI after all operations
    - Show summary message (e.g., "Deleted 8 of 10 sessions, 2 failed")
  - [ ] 3.5 Create deletion progress indicator
    - Show progress during bulk deletion
    - Display "Deleting X of Y..." status message
    - Update in real-time using tea.Cmd for async operations
    - Use `bubbles/progress` for visual progress bar
  - [ ] 3.6 Handle deletion errors gracefully
    - Catch permission errors and display helpful message
    - Continue bulk operations even if individual deletions fail
    - Log failed deletions with file paths
    - Offer retry option for failed operations
    - Don't remove from registry if trash operation fails
  - [ ] 3.7 Update UI after deletions
    - Remove deleted sessions from visibleSessions list
    - Update session counts in tree view
    - Adjust selection to next available session
    - Clear marked sessions map after bulk delete
    - Refresh viewport to maintain proper layout
  - [ ] 3.8 Ensure deletion operation tests pass
    - Run ONLY the 3-5 tests written in 3.1
    - Verify single and bulk deletion work

**Acceptance Criteria:**
- Session marking with Space key works
- Single deletion moves session to trash and updates UI
- Bulk deletion processes all marked sessions
- Progress indicator shows during bulk operations
- Errors handled gracefully without crashing
- Registry and UI updated correctly after deletions
- Success/failure messages displayed
- Tests pass for deletion operations

---

### Task Group 4: Active Session Detection & Safeguards
**Complexity:** Low
**Dependencies:** Task Groups 1, 2, 3

- [ ] 4.0 Implement active session detection and safeguards
  - [ ] 4.1 Write 2-3 focused tests for safeguards
    - Test detecting recently modified sessions
    - Test warning for active sessions
    - Skip exhaustive detection logic testing
  - [ ] 4.2 Implement recent session detector
    - Create `IsRecentlyModified(session *Session, threshold time.Duration) bool`
    - Default threshold: 1 hour
    - Use `time.Since(session.lastModifiedAt) < threshold`
    - Return true if session was modified recently
  - [ ] 4.3 Add warnings to confirmation dialogs
    - Check if session is recently modified before showing dialog
    - Add prominent warning message if session is recent
    - Highlight warning in red or orange color
    - Suggest user verify session is not currently in use
  - [ ] 4.4 Implement active session skip in bulk operations
    - During bulk deletion, check each session before deletion
    - Skip recently modified sessions (< 1 hour) by default
    - Count skipped sessions separately
    - Include skipped count in summary message
    - Optionally allow override with extra confirmation flag
  - [ ] 4.5 Add override option for active sessions
    - Add optional force flag to deletion functions
    - Show extra confirmation prompt for recent sessions
    - "This session was modified recently. Delete anyway? [Y]es/[N]o"
    - Proceed only on explicit confirmation
  - [ ] 4.6 Ensure safeguard tests pass
    - Run ONLY the 2-3 tests written in 4.1
    - Verify warnings displayed correctly

**Acceptance Criteria:**
- Recently modified sessions detected correctly
- Warnings displayed in confirmation dialogs
- Bulk operations skip active sessions by default
- Override option available with extra confirmation
- Summary includes skipped session count
- Tests pass for safeguard logic

---

### Task Group 5: Update Project Documentation
**Complexity:** Low
**Dependencies:** Task Groups 1, 2, 3, 4

- [ ] 5.0 Update README.md and CLAUDE.md with cleanup feature
  - [ ] 5.1 Update README.md
    - Add "Session Cleanup" to features list with description
    - Add keyboard shortcuts for deletion (d for single, D for bulk, Space to mark)
    - Explain trash system and safe deletion mechanism
    - Document active session safeguards
  - [ ] 5.2 Update CLAUDE.md
    - Document trash directory structure and file organization
    - Document confirmation dialog pattern in Bubble Tea
    - Document bulk operation progress tracking
    - Document active session detection logic
    - Add internal/cleanup package to package structure section

**Acceptance Criteria:**
- README.md features list includes session cleanup
- CLAUDE.md documents cleanup architecture and safety mechanisms
- Documentation accurately reflects implemented functionality

---

## Testing Strategy

This feature follows a minimal testing approach:
- **Task Groups 1-4:** Each writes 2-5 focused tests (approximately 9-15 tests total)
- **Focus:** Trash operations, dialog handling, deletion logic, safeguards
- **Defer:** Edge cases, complex error scenarios, undo functionality

## Execution Order

Recommended implementation sequence:
1. **Task Group 1:** Trash system and safe deletion (foundation)
2. **Task Group 2:** Confirmation dialogs and UI (user interaction)
3. **Task Group 3:** Single and bulk deletion operations (core functionality)
4. **Task Group 4:** Active session detection and safeguards (safety layer)

## Integration Points

- **Session Discovery:** Uses `Session` structs and `Registry` for data access
- **Session List:** Integrates with SessionListModel for deletion UI
- **Session Filtering:** Works with filtered lists (only visible sessions marked)
- **Main Layout:** Dialogs overlay entire TUI layout

## Notes

- All deletions go to trash first (no permanent delete in MVP)
- Trash allows manual recovery outside TUI
- Timestamp suffix prevents filename conflicts in trash
- Bulk operations show progress for better UX
- Active session detection prevents accidental deletion
- Errors don't crash app - display messages and continue
- Registry updates keep in-memory state consistent
- Auto-clean trash after 30 days (optional background task)
