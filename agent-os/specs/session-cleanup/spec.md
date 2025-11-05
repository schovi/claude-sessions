# Specification: Session Cleanup Operations

## Goal
Enable safe deletion of sessions with confirmation dialogs, bulk operations, and safeguards against deleting active or important sessions.

## User Stories
- As a user with accumulated sessions, I want to delete old sessions so that I can keep my workspace tidy
- As a cautious user, I want confirmation before deletion so that I don't accidentally remove important sessions

## Specific Requirements

**Implement single session deletion**
- Press `d` on selected session to initiate delete action
- Show confirmation dialog with session title and metadata
- Require explicit confirmation (y/n) before proceeding with deletion
- Delete session file from filesystem using os.Remove()
- Remove session from in-memory data structures
- Update session list and counts after successful deletion
- Show success message with session name after deletion
- Handle deletion errors gracefully with error message display

**Support bulk deletion operations**
- Press `Space` to mark/unmark sessions for bulk operations
- Show visual indicator on marked sessions (checkbox or highlight)
- Press `D` (shift+d) to delete all marked sessions
- Display bulk confirmation dialog showing count and list of sessions to delete
- Perform deletions sequentially with progress indicator
- Show summary after bulk operation (N deleted, M failed)
- Allow canceling bulk operation before confirmation

**Implement safe deletion with backup**
- Move deleted sessions to trash/archive directory before permanent removal
- Create `~/.claude/trash/` directory for soft-deleted sessions
- Maintain original directory structure in trash for easy restoration
- Add timestamp to trashed filename to prevent conflicts
- Provide option to permanently delete (bypass trash) with extra confirmation
- Auto-clean trash folder for sessions older than 30 days (optional background task)

**Show confirmation dialog with session details**
- Display session title prominently in dialog
- Show last modified date and message count
- Warn if session was recently modified (< 24 hours)
- Indicate if session appears active or important
- Show full file path for reference
- Highlight destructive action with red or warning color
- Provide clear "Yes" / "No" options with keyboard shortcuts

**Prevent deletion of active sessions**
- Detect currently open sessions by checking for lock files or recent activity
- Warn user if attempting to delete session modified in last hour
- Allow override with extra confirmation for recent sessions
- Skip active sessions in bulk operations with notification

**Display progress indicators for operations**
- Show spinner or progress bar during deletion operations
- Display current operation status (e.g., "Deleting 3 of 10...")
- Update UI in real-time for bulk operations
- Show completion message with summary statistics
- Handle long-running operations without blocking UI

**Handle deletion errors gracefully**
- Catch file permission errors and display helpful message
- Continue bulk operations even if individual deletions fail
- Log failed deletions for user review
- Provide retry option for failed deletions
- Restore partial state if bulk operation is interrupted

**Update UI after deletion**
- Remove deleted sessions from session list immediately
- Update session counts in tree view and list header
- Adjust selection to next available session
- Refresh viewport to maintain proper layout
- Clear marked sessions list after successful bulk delete
- Show toast or status message confirming operation

## Visual Design
No visual assets provided. Confirmation dialog:

```
╭─ Confirm Deletion ────────────────────────────╮
│                                               │
│  Delete session?                              │
│                                               │
│  "Claude Session Discovery & Parsing"         │
│  Last modified: 2 hours ago                   │
│  Messages: 45                                 │
│                                               │
│  ⚠️  This action will move the session to     │
│     trash. You can restore it later.          │
│                                               │
│  [Y]es, delete    [N]o, cancel                │
│                                               │
╰───────────────────────────────────────────────╯
```

Bulk deletion dialog:
```
╭─ Confirm Bulk Deletion ───────────────────────╮
│                                               │
│  Delete 5 sessions?                           │
│                                               │
│  • Claude Session Discovery & Parsing         │
│  • Folder Hierarchy Tree View                 │
│  • Per-Folder Session List                    │
│  • Session Filtering System                   │
│  • Settings Detail Panel                      │
│                                               │
│  ⚠️  This action will move sessions to trash. │
│                                               │
│  [Y]es, delete all    [N]o, cancel            │
│                                               │
╰───────────────────────────────────────────────╯
```

## Existing Code to Leverage

**Go os package for file operations**
- Use `os.Remove(path)` to delete session files
- Use `os.Rename(src, dst)` to move sessions to trash
- Use `os.MkdirAll(path, perm)` to create trash directory
- Use `os.Stat(path)` to check file existence and permissions
- Handle errors from file operations with specific error types

**Go filepath for path manipulation**
- Use `filepath.Join()` to construct trash directory paths
- Use `filepath.Base()` to extract filename from full path
- Use `filepath.Dir()` to get parent directory
- Maintain relative path structure when moving to trash

**Session data from discovery layer**
- Access Session struct with UUID, path, and metadata
- Update Project.sessions slice after deletion
- Recalculate session counts in tree nodes
- Trigger UI refresh with updated session data

**Bubble Tea commands for async operations**
- Use tea.Cmd to perform file operations asynchronously
- Return messages indicating operation success or failure
- Handle messages in Update method to update model state
- Use tea.Sequence for sequential bulk deletion operations

**Lipgloss for dialog styling**
- Create modal dialog overlay with border and shadow
- Center dialog on screen using Lipgloss alignment
- Style destructive actions in red or warning color
- Highlight default action (No/cancel) for safety

**Bubble Tea key bindings for confirmations**
- Capture 'y' key for confirmation
- Capture 'n' or Esc key for cancellation
- Block other key inputs while dialog is active
- Return to normal operation after dialog closes

**Progress tracking for bulk operations**
- Maintain counter for completed operations
- Calculate percentage complete for progress bar
- Use `bubbles/progress` component for visual progress indicator
- Update progress in real-time using tea.Tick commands

## Out of Scope
- Undo deletion after confirmation (trash restoration is separate feature)
- Archiving sessions to compressed format
- Exporting sessions before deletion
- Scheduling automatic cleanup operations
- Deletion based on complex criteria (query builder)
- Session backup to cloud storage
- Permanent deletion without trash (MVP uses trash only)
- Deletion history or audit log
- Recovering deleted sessions from trash within TUI (manual file restore for MVP)
- Selective deletion of session content (partial cleanup)
