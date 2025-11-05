# Specification: Per-Folder Session List

## Goal
Display all Claude sessions for the currently selected folder in a scrollable list with relevant metadata, supporting keyboard navigation and selection.

## User Stories
- As a user, I want to see all sessions in the selected folder so that I can choose which session to inspect or manage
- As a developer, I want to see session metadata at a glance so that I can identify the right session quickly

## Specific Requirements

**Display session list for selected folder**
- Show sessions only for the currently selected folder in tree view
- Sort sessions by last modified timestamp (most recent first) by default
- Display empty state message when folder has no sessions
- Update list automatically when folder selection changes in tree
- Show total session count in list header
- Limit initial display to visible viewport (virtual scrolling for performance)

**Render session metadata in list items**
- Display session title from parsed summary field
- Show relative timestamp (e.g., "2 hours ago", "3 days ago") for last modified time
- Display message count with icon (e.g., "💬 24 messages")
- Show session status indicators: blank session badge, corrupted badge, active badge
- Display git branch if available (e.g., "main" in subtle text)
- Truncate long titles with ellipsis to fit viewport width
- Highlight currently selected session with distinct background color

**Implement keyboard navigation**
- j or Down arrow: move selection down to next session
- k or Up arrow: move selection up to previous session
- Enter: view session details in detail panel or open session action
- Space: toggle session selection for bulk operations (future use)
- g: jump to first session in list
- G: jump to last session in list
- /: activate search/filter mode for sessions
- Tab: switch focus to another panel (tree, details, filters)

**Handle viewport scrolling**
- Display sessions within fixed viewport height
- Auto-scroll list when selection moves beyond visible area
- Show scroll indicators (up/down arrows) when more content exists
- Maintain smooth scrolling experience with keyboard navigation
- Keep selected session centered in viewport when possible

**Show visual session status**
- Use color coding: green for recent (< 24h), yellow for moderate (< 7d), gray for old (> 7d)
- Show warning icon for corrupted sessions
- Show empty icon for blank sessions (no meaningful content)
- Display pinned or favorite indicator if session marked as important (future enhancement hook)

**Optimize list rendering**
- Only render visible list items within viewport (virtual list)
- Batch list updates to prevent flickering during rapid navigation
- Cache rendered list item strings for unchanged sessions
- Handle terminal resize and adjust item widths dynamically

**Support focus state management**
- Show distinct visual styling when session list panel has focus vs. unfocused
- Allow focus switching between tree, session list, and detail panels via Tab/Shift+Tab
- Preserve selection when focus leaves and returns to panel
- Show keyboard shortcuts hint at bottom when panel has focus

## Visual Design
No visual assets provided. List design:

```
Sessions in /Users/schovi/work/claude-sessions (3)
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

▸ Claude Session Discovery & Parsing             2h ago  💬 45  [main]
  Folder Hierarchy Tree View                     1d ago  💬 32  [feature/tree]
  Per-Folder Session List                        3d ago  💬 18  [main]
```

## Existing Code to Leverage

**Bubble Tea list component from Bubbles**
- Use `bubbles/list` package for built-in list view with filtering and pagination
- Implement list.Item interface for session items
- Configure list with custom delegate for session item rendering
- Handle list key bindings in Update method
- Use list's built-in filtering for search functionality

**Session data from discovery layer**
- Access parsed Session structs from session discovery module
- Filter sessions by project path matching selected tree node
- Sort sessions using Go's sort.Slice with timestamp comparator
- Access session metadata fields: title, lastModifiedAt, messageCount, gitBranch, isBlank, isCorrupted

**Lipgloss for list item styling**
- Define style for selected vs. unselected items
- Create consistent color scheme for status indicators
- Use Lipgloss width constraints for responsive item rendering
- Apply conditional styles based on session age and status

**Bubble Tea viewport for scrolling**
- Use `bubbles/viewport` if not using built-in list component
- Configure viewport dimensions based on terminal size
- Handle viewport scroll position synchronized with selection
- Update viewport content on session list changes

**Time formatting for relative timestamps**
- Use `time.Since()` to calculate time difference from now
- Format relative time strings (hours, days, weeks) with custom function
- Fall back to absolute date for very old sessions (> 30 days)
- Use consistent timezone handling across the application

## Out of Scope
- Inline session preview or content snippet display
- Session renaming from list view
- Drag and drop reordering of sessions
- Custom sorting options (only last modified for MVP)
- Session tagging or categorization
- Multi-column list view with sortable columns
- Session quick actions menu in list
- Exporting session list to file
- Filtering by session metadata beyond search
- Persistent selection across application restarts
