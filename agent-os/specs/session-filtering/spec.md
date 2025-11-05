# Specification: Session Filtering System

## Goal
Provide keyboard-driven filtering to hide blank, old, or inactive sessions from the session list, helping users focus on relevant sessions.

## User Stories
- As a power user with many sessions, I want to hide blank and old sessions so that I can focus on active work
- As a user, I want visual feedback on active filters so that I understand what sessions are being hidden

## Specific Requirements

**Implement filter toggle keyboard shortcuts**
- Press `f` to open filter menu with available filter options
- Press `b` to toggle "Hide blank sessions" filter
- Press `o` to toggle "Hide old sessions" filter
- Press `i` to toggle "Hide inactive sessions" filter
- Press `a` to toggle all filters on/off at once
- Press `c` to clear all active filters
- Show filter menu with current state when activated
- Allow stacking multiple filters simultaneously

**Define filter criteria clearly**
- Blank sessions: sessions with 2 or fewer messages (only summary and initial message)
- Old sessions: sessions with last modified timestamp older than configurable threshold (default 30 days)
- Inactive sessions: sessions not modified in last 7 days and with fewer than 10 messages
- Corrupted sessions: sessions that failed to parse correctly (always visible with warning)

**Apply filters to session list**
- Filter sessions in-memory before rendering list
- Preserve original session data (non-destructive filtering)
- Update session list immediately when filter toggles change
- Maintain selection position if selected session remains visible
- Move selection to nearest visible session if current selection filtered out
- Update session count in list header to show "X of Y sessions" when filters active

**Display active filter indicators**
- Show filter badges in header area (e.g., "Filters: [Blank] [Old]")
- Use distinct color for filter badges to draw attention
- Display filter criteria in tooltip or help text
- Show count of filtered-out sessions (e.g., "Hiding 15 sessions")
- Indicate when no filters are active with subtle text

**Persist filter preferences**
- Save filter state to configuration file (~/.config/claude-sessions/config.json)
- Load saved filter preferences on application startup
- Allow users to set default filters in config file manually
- Preserve filter state per view (per-folder vs. global session view)

**Handle edge cases**
- Display all sessions when filters would hide everything (prevent empty list confusion)
- Show helpful message when all sessions are filtered out
- Handle filter logic correctly for sessions missing metadata fields
- Validate filter thresholds are positive numbers
- Provide sensible defaults for filter criteria

**Make filters configurable**
- Allow customizing old session threshold via config file (days)
- Allow customizing inactive session criteria (days + message count)
- Support disabling specific filters entirely via config
- Validate configuration values and fall back to defaults on invalid input

## Visual Design
No visual assets provided. Filter UI:

```
Sessions in /Users/schovi/work/claude-sessions (12 of 28)
Filters: [Blank] [Old]  |  Hiding 16 sessions
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

▸ Claude Session Discovery & Parsing        2h ago  💬 45
  Folder Hierarchy Tree View                1d ago  💬 32
```

Filter menu when pressing `f`:
```
Filter Options
━━━━━━━━━━━━━━
[x] Hide blank sessions (b)
[x] Hide old sessions (o)
[ ] Hide inactive sessions (i)
━━━━━━━━━━━━━━
(a) Toggle all  (c) Clear all  (Esc) Close
```

## Existing Code to Leverage

**Session metadata from discovery layer**
- Access isBlank, isCorrupted fields from Session struct
- Use lastModifiedAt timestamp for age calculations
- Use messageCount field for inactive session logic
- Leverage existing session list data without duplication

**Go filter functions with closures**
- Create filter predicate functions that return bool for each session
- Use functional composition to combine multiple filter predicates
- Implement filter as: `filteredSessions = filter(sessions, combinedPredicate)`
- Cache filter results until filter state or session data changes

**Bubble Tea model for filter state**
- Add filter state to main application model (activeFilters map[string]bool)
- Update filter state in Update method on filter toggle key messages
- Recalculate filtered sessions in View method or memoized function
- Use Bubble Tea's tea.Cmd for async config persistence

**Time-based filtering logic**
- Use `time.Since(session.lastModifiedAt)` to calculate session age
- Compare against `time.Hour * 24 * 30` for 30-day threshold
- Make threshold configurable with `time.Duration` type
- Handle missing timestamps gracefully (consider as very old)

**Configuration file for persistence**
- Use Go's encoding/json to read/write config file
- Define Config struct with Filters field containing thresholds
- Use os.UserConfigDir() to locate appropriate config directory
- Create config directory if it doesn't exist on first save

**Bubble Tea help component for filter shortcuts**
- Use `bubbles/help` to show available filter key bindings
- Display help at bottom of screen with context-sensitive shortcuts
- Include filter shortcuts in help view when session list has focus

## Out of Scope
- Complex filter queries with boolean logic (AND/OR/NOT operators)
- Filtering by session content or conversation text
- Filtering by git branch or working directory
- Custom filter creation by users via UI
- Filter presets or saved filter combinations
- Temporary filters that don't persist
- Filter history or undo functionality
- Filtering across multiple projects simultaneously in tree view
- Advanced filter UI with sliders for thresholds
- Real-time filter updates as sessions change
