# Task Breakdown: Settings Detail Panel

## Overview
**Complexity:** Medium
**Total Tasks:** 10 grouped into 3 task groups
**Dependencies:** Session Discovery & Parsing (for Settings struct)

This feature displays Claude configuration including permissions, MCP servers, plugins, and status line settings in a dedicated detail panel.

## Task List

### Task Group 1: Settings Data Parsing & Organization
**Complexity:** Low
**Dependencies:** Session Discovery (Settings struct)

- [ ] 1.0 Parse and organize settings data
  - [ ] 1.1 Write 2-4 focused tests for settings parsing
    - Test parsing permissions from settings.json
    - Test grouping permissions by category
    - Test plugin extraction
    - Skip exhaustive edge case testing
  - [ ] 1.2 Enhance settings parser (if needed)
    - Verify existing `ParseSettings()` from discovery layer covers all fields
    - Add any missing fields: statusLine command, MCP server details
    - Handle malformed settings gracefully with defaults
  - [ ] 1.3 Create permission categorizer
    - Implement `CategorizePermissions(allow []string) map[string][]string`
    - Group permissions into categories: "Tools", "MCP Servers", "Bash Commands"
    - Parse permission patterns:
      - "WebFetch" or "WebFetch(*)" -> Tools category
      - "mcp__jetbrains__*" -> MCP Servers category (extract server name "jetbrains")
      - "Bash(ls:*)" or "Bash(git:status)" -> Bash Commands category
    - Return map of category to permission list
  - [ ] 1.4 Create bash command parser
    - Implement `ParseBashPermissions(bashPerms []string) map[string][]string`
    - Extract command name from pattern "Bash(command:operation)"
    - Group operations by command (e.g., git: [status, log, diff])
    - Handle wildcard patterns "Bash(ls:*)"
  - [ ] 1.5 Create plugin formatter
    - Implement `FormatPlugin(id string, enabled bool) (name string, status string)`
    - Parse plugin ID format "owner@plugin-name"
    - Return readable name and status indicator (✓ or ✗)
  - [ ] 1.6 Ensure settings parsing tests pass
    - Run ONLY the 2-4 tests written in 1.1
    - Verify categorization works correctly

**Acceptance Criteria:**
- Permissions categorized into logical groups
- Bash commands parsed and grouped by command type
- Plugin IDs formatted for readability
- Settings parser handles malformed data gracefully
- Tests pass for settings parsing

---

### Task Group 2: Settings Panel Rendering
**Complexity:** Medium
**Dependencies:** Task Group 1

- [ ] 2.0 Implement settings panel rendering
  - [ ] 2.1 Write 2-3 focused tests for rendering
    - Test rendering permissions sections
    - Test rendering with missing settings
    - Skip exhaustive visual testing
  - [ ] 2.2 Create Lipgloss styles for settings panel
    - Define panel border style with title
    - Define section header style (bold, with separator)
    - Define key-value pair styles
    - Define enabled/disabled indicator styles (✓ green, ✗ red)
    - Define category group styles with indentation
  - [ ] 2.3 Implement permissions section renderer
    - Create `RenderPermissions(categorized map[string][]string) string`
    - Render section header: "Permissions (X total)"
    - For each category:
      - Render category header with icon (├─)
      - Render indented permission list
      - Group related items (e.g., "git: status, log, diff")
    - Use tree-style formatting with ├─ and └─
  - [ ] 2.4 Implement plugins section renderer
    - Create `RenderPlugins(plugins map[string]bool) string`
    - Render section header: "Plugins (X configured)"
    - List each plugin with formatted name and status indicator
    - Show enabled count vs total
  - [ ] 2.5 Implement status line section renderer
    - Create `RenderStatusLine(statusLine StatusLineConfig) string`
    - Render section header: "Status Line"
    - Display command with label
    - Handle missing status line config
  - [ ] 2.6 Create complete settings renderer
    - Create `RenderSettings(settings *Settings) string`
    - Combine all section renderers
    - Add spacing between sections
    - Apply panel border and title
    - Handle empty/missing settings with "No settings configured" message
  - [ ] 2.7 Ensure rendering tests pass
    - Run ONLY the 2-3 tests written in 2.1
    - Verify rendering produces expected output

**Acceptance Criteria:**
- Settings rendered in organized sections
- Permissions grouped and indented correctly
- Plugins display with status indicators
- Status line information shown
- Empty state handled gracefully
- Rendering tests pass

---

### Task Group 3: Settings Panel Bubble Tea Integration
**Complexity:** Low
**Dependencies:** Task Groups 1, 2

- [ ] 3.0 Build settings detail panel component
  - [ ] 3.1 Write 2-3 focused tests for panel interaction
    - Test scrolling through long settings
    - Test panel updates when selection changes
    - Skip exhaustive interaction testing
  - [ ] 3.2 Create settings panel Bubble Tea model
    - Define `SettingsPanelModel` struct with fields: settings *Settings, viewport viewport.Model, width, height int, focused bool
    - Implement `Init() tea.Cmd` method
    - Set up viewport for scrolling
  - [ ] 3.3 Implement Update method
    - Handle viewport scrolling (j/k or arrow keys) when focused
    - Handle Tab: switch focus to other panels
    - Listen for custom message when tree selection changes (future: project-specific settings)
    - Update viewport content when settings change
  - [ ] 3.4 Implement View method
    - Render settings using `RenderSettings()` from Task Group 2
    - Update viewport content with rendered settings
    - Apply focused/unfocused styling to panel border
    - Return viewport view for display
  - [ ] 3.5 Handle window resize
    - Listen for `tea.WindowSizeMsg`
    - Update model width and height
    - Resize viewport dimensions
    - Maintain scroll position
  - [ ] 3.6 Implement settings caching and refresh
    - Cache rendered settings output
    - Only re-render when settings data changes
    - Optionally watch settings file modification time
    - Add manual refresh command (r key) to reload settings
  - [ ] 3.7 Ensure panel interaction tests pass
    - Run ONLY the 2-3 tests written in 3.1
    - Verify scrolling and updates work

**Acceptance Criteria:**
- Settings panel integrates with Bubble Tea framework
- Viewport scrolling works for long settings
- Focus state management works correctly
- Window resize handled gracefully
- Settings refresh on file changes (optional)
- Panel interaction tests pass

---

### Task Group 4: Update Project Documentation
**Complexity:** Low
**Dependencies:** Task Groups 1, 2, 3

- [ ] 4.0 Update README.md and CLAUDE.md with settings panel feature
  - [ ] 4.1 Update README.md
    - Add "Settings Detail Panel" to features list with description
    - Explain what settings are displayed (permissions, plugins, MCP servers)
    - Add keyboard shortcuts for panel scrolling and refresh
  - [ ] 4.2 Update CLAUDE.md
    - Document settings parsing and categorization logic
    - Document SettingsPanelModel structure
    - Document permission grouping algorithm
    - Add internal/settings package to package structure section

**Acceptance Criteria:**
- README.md features list includes settings detail panel
- CLAUDE.md documents settings panel architecture
- Documentation accurately reflects implemented functionality

---

## Testing Strategy

This feature follows a minimal testing approach:
- **Task Groups 1-3:** Each writes 2-4 focused tests (approximately 6-10 tests total)
- **Focus:** Settings parsing, categorization, rendering, scrolling
- **Defer:** Edge cases, file watching, complex permission patterns

## Execution Order

Recommended implementation sequence:
1. **Task Group 1:** Settings parsing and organization (data layer)
2. **Task Group 2:** Settings rendering (visual layer)
3. **Task Group 3:** Bubble Tea integration (interactive layer)

## Integration Points

- **Session Discovery:** Uses `Settings` struct and `ParseSettings()` from discovery layer
- **Main Layout:** Settings panel occupies right or bottom panel of TUI
- **Tree View:** Future enhancement for project-specific settings display

## Notes

- Use `bubbles/viewport` for scrolling long settings content
- Parse permission patterns to extract meaningful names
- Group related permissions for better readability
- Always show global settings for MVP
- Future enhancement: compare global vs project-specific settings
- Handle missing settings.json gracefully with defaults
- Use Lipgloss for consistent styling with tree and list panels
