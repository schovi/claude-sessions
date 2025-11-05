# Task Breakdown: Session Filtering System

## Overview
**Complexity:** Low
**Total Tasks:** 8 grouped into 2 task groups
**Dependencies:** Session Discovery & Parsing, Per-Folder Session List

This feature adds keyboard-driven filtering to hide blank, old, or inactive sessions with visual feedback and persistent preferences.

## Task List

### Task Group 1: Filter Logic & Predicates
**Complexity:** Low
**Dependencies:** Session Discovery, Session List

- [ ] 1.0 Implement filter predicates and logic
  - [ ] 1.1 Write 2-4 focused tests for filter logic
    - Test blank session filter predicate
    - Test old session filter predicate
    - Test combining multiple filters
    - Skip exhaustive edge case testing
  - [ ] 1.2 Define filter types and configuration
    - Create `FilterType` enum: BlankSessions, OldSessions, InactiveSessions
    - Create `FilterConfig` struct with fields: oldSessionThresholdDays int, inactiveSessionDays int, inactiveMessageThreshold int
    - Set sensible defaults: 30 days for old, 7 days + 10 messages for inactive
  - [ ] 1.3 Implement filter predicate functions
    - Create `IsBlankSession(session *Session) bool`
      - Return true if messageCount <= 2
    - Create `IsOldSession(session *Session, thresholdDays int) bool`
      - Calculate age using `time.Since(session.lastModifiedAt)`
      - Return true if age > threshold
    - Create `IsInactiveSession(session *Session, days, msgThreshold int) bool`
      - Check lastModifiedAt > days AND messageCount < msgThreshold
      - Return true if both conditions met
  - [ ] 1.4 Create filter state manager
    - Define `FilterState` struct with fields: activeFilters map[FilterType]bool, config FilterConfig
    - Implement `IsFilterActive(filterType FilterType) bool`
    - Implement `ToggleFilter(filterType FilterType)`
    - Implement `ClearAllFilters()`
    - Implement `ToggleAllFilters()`
  - [ ] 1.5 Implement session filter application
    - Create `ApplyFilters(sessions []*Session, filterState *FilterState) []*Session`
    - Iterate sessions and check each active filter
    - Exclude session if any active filter matches
    - Always include corrupted sessions (show warnings)
    - Return filtered slice (non-destructive)
  - [ ] 1.6 Ensure filter logic tests pass
    - Run ONLY the 2-4 tests written in 1.1
    - Verify filter predicates work correctly

**Acceptance Criteria:**
- Filter predicates correctly identify blank, old, and inactive sessions
- Filter state manager tracks active filters
- ApplyFilters function correctly excludes sessions based on active filters
- Corrupted sessions always visible
- Tests pass for filter logic

---

### Task Group 2: Filter UI & Configuration Persistence
**Complexity:** Low
**Dependencies:** Task Group 1

- [ ] 2.0 Build filter UI and persistence
  - [ ] 2.1 Write 2-3 focused tests for filter UI
    - Test filter toggle updates model state
    - Test filter persistence
    - Skip exhaustive UI interaction testing
  - [ ] 2.2 Add filter state to session list model
    - Add `filterState *FilterState` field to SessionListModel
    - Initialize with default configuration
    - Update session filtering in View to apply active filters
  - [ ] 2.3 Implement filter toggle key handling
    - Handle 'f' key: open filter menu overlay
    - Handle 'b' key: toggle blank sessions filter
    - Handle 'o' key: toggle old sessions filter
    - Handle 'i' key: toggle inactive sessions filter
    - Handle 'a' key: toggle all filters
    - Handle 'c' key: clear all filters
    - Recalculate visible sessions after each toggle
  - [ ] 2.4 Create filter menu overlay
    - Render modal overlay showing filter options
    - Display each filter with checkbox [x] or [ ]
    - Show keyboard shortcuts for each filter
    - Display "Toggle all" and "Clear all" options
    - Style with Lipgloss border and centered on screen
    - Close menu on Esc key
  - [ ] 2.5 Display active filter indicators
    - Add filter badges to session list header
    - Show "Filters: [Blank] [Old] [Inactive]" for active filters
    - Display count of hidden sessions (e.g., "Hiding 15 sessions")
    - Update session count to show "X of Y sessions"
    - Use distinct color for filter badges
  - [ ] 2.6 Implement configuration persistence
    - Create config directory: `~/.config/claude-sessions/` using `os.UserConfigDir()`
    - Define `Config` struct with Filters field containing FilterConfig and active filters
    - Implement `SaveConfig(config *Config) error` using `encoding/json`
    - Implement `LoadConfig() (*Config, error)` with defaults on error
    - Save config file whenever filters change
  - [ ] 2.7 Load saved preferences on startup
    - Load config during application initialization
    - Apply saved filter state to FilterState
    - Apply saved thresholds to FilterConfig
    - Fall back to defaults if config missing or invalid
  - [ ] 2.8 Ensure filter UI tests pass
    - Run ONLY the 2-3 tests written in 2.1
    - Verify filter toggles work
    - Verify persistence works

**Acceptance Criteria:**
- Filter toggle keyboard shortcuts work correctly
- Filter menu displays current state
- Active filter indicators shown in list header
- Session count updates to reflect hidden sessions
- Filter preferences persist across restarts
- Configuration loads successfully with defaults on errors
- Tests pass for filter UI and persistence

---

### Task Group 3: Update Project Documentation
**Complexity:** Low
**Dependencies:** Task Groups 1, 2

- [ ] 3.0 Update README.md and CLAUDE.md with filtering feature
  - [ ] 3.1 Update README.md
    - Add "Session Filtering" to features list with description
    - Add keyboard shortcuts for filters (f, b, o, i, a, c)
    - Explain filter types (blank, old, inactive sessions)
  - [ ] 3.2 Update CLAUDE.md
    - Document filter predicate pattern and composition
    - Document FilterState and FilterConfig structures
    - Document configuration persistence mechanism
    - Add filter logic to session list architecture section

**Acceptance Criteria:**
- README.md features list includes session filtering
- CLAUDE.md documents filter architecture and predicates
- Documentation accurately reflects implemented functionality

---

## Testing Strategy

This feature follows a minimal testing approach:
- **Task Groups 1-2:** Each writes 2-4 focused tests (approximately 4-7 tests total)
- **Focus:** Filter predicates, toggle logic, persistence
- **Defer:** Edge cases, validation, complex filter combinations

## Execution Order

Recommended implementation sequence:
1. **Task Group 1:** Filter logic and predicates (filtering engine)
2. **Task Group 2:** UI integration and persistence (user-facing features)

## Integration Points

- **Session List:** Integrates with SessionListModel to filter displayed sessions
- **Configuration:** Reads/writes to `~/.config/claude-sessions/config.json`
- **Session Discovery:** Uses Session metadata to evaluate filter predicates

## Notes

- Filter application is non-destructive (original data preserved)
- Use functional approach with predicate functions for clean code
- Configuration persistence prevents re-configuring filters each session
- Always show corrupted sessions with warnings (don't filter)
- Provide clear visual feedback on which filters are active
- Handle missing config gracefully with sensible defaults
- Thresholds configurable in config file for power users
