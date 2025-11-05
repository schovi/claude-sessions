# Product Roadmap

## MVP Features (Priority Order)

1. [x] **Claude Session Discovery & Parsing** — Build core functionality to recursively scan filesystem for Claude session directories, parse session JSON files, and extract key metadata (timestamps, conversation length, settings). Establish data models for sessions, folders, and settings. `Medium`

2. [x] **Folder Hierarchy Tree View** — Implement interactive tree navigation UI using Bubble Tea that displays all folders containing Claude sessions or settings. Support keyboard navigation (arrow keys, expand/collapse), visual indicators for folder types (sessions, settings, both), and folder selection state. `Medium`

3. [ ] **Per-Folder Session List** — Display all valid sessions within the currently selected folder in a scrollable list view. Show session metadata (creation date, last modified, conversation count), support keyboard selection, and handle empty state when no sessions exist. `Low`

4. [ ] **Global Session View with Sorting** — Create alternate view mode showing all sessions across all folders in a unified list. Implement sorting by last usage timestamp (most recent first), display project path alongside each session, and allow toggling between folder view and global view. `Medium`

5. [ ] **Session Filtering System** — Add filtering capabilities to identify and optionally hide blank sessions (no messages) and old sessions (configurable age threshold). Implement filter toggle UI, visual indicators for filtered items, and persistent filter preferences. `Low`

6. [ ] **Settings Detail Panel** — Build detail view that displays Claude configuration for selected folder, including MCP tool list, enabled features, and project-specific settings. Parse .claude/settings.json or equivalent config files and format for readable display. `Medium`

7. [ ] **Session Cleanup Operations** — Implement safe session deletion with confirmation dialog, support for selecting single or multiple sessions, move-to-trash functionality (vs. permanent delete), and success/error feedback. Include safeguards against deleting active sessions. `High`

8. [ ] **Search and Filter Interface** — Add fuzzy search across session content and folder names, implement filter UI for date ranges and session types, highlight search matches in results, and support quick filter shortcuts. `Medium`

## Post-MVP Enhancements

9. [ ] **Bulk Operations** — Enable multi-select mode for sessions, implement bulk delete/archive actions, add progress indicators for batch operations, and provide summary of completed operations. `Medium`

10. [ ] **Settings Comparison View** — Create side-by-side comparison UI for Claude settings between two selected folders, highlight differences in MCP tools and configuration, and suggest standardization options. `High`

11. [ ] **Session Export** — Export session metadata to JSON/CSV format, support selective export (current folder, filtered results, or all), include session content optionally, and provide export location configuration. `Low`

12. [ ] **Session Archive** — Create archive functionality separate from delete, maintain archive directory structure, support restore from archive, and implement archive browsing within TUI. `Medium`

> Notes
> - Features are ordered by technical dependencies (discovery/parsing must come first) and progressive UI build-up (tree -> lists -> filtering -> cleanup)
> - Each feature represents end-to-end functionality including data layer, UI components, and keyboard interactions
> - Complexity estimates account for Bubble Tea learning curve and JSON parsing edge cases
> - Session cleanup is marked high complexity due to safety requirements and error handling needs
