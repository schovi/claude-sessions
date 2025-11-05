# Specification: Settings Detail Panel

## Goal
Display Claude configuration for the selected folder including enabled tools, MCP servers, permissions, and plugins in a readable format within a dedicated TUI panel.

## User Stories
- As an engineering lead, I want to see Claude settings for each project so that I can audit tool configurations across repositories
- As a user, I want to understand which MCP servers and plugins are enabled so that I can troubleshoot unexpected behavior

## Specific Requirements

**Parse global Claude settings**
- Read `~/.claude/settings.json` from Claude home directory
- Parse permissions object containing allow, deny, and ask arrays
- Extract tool permissions from allow list (e.g., "WebFetch", "Bash(ls:*)")
- Parse enabledPlugins object mapping plugin IDs to enabled state
- Extract statusLine configuration with type and command
- Handle missing or malformed settings.json gracefully with default values

**Display permissions in organized sections**
- Group permissions by category: Tools, MCP Servers, Bash Commands
- Show tool names without decorators (e.g., "WebFetch" not "WebFetch(*)")
- Parse Bash command patterns and group by command type
- Display MCP server permissions with server name extracted from prefix
- Show count of permissions in each category
- Use collapsible sections for long permission lists

**Show enabled plugins and status**
- List all plugins from enabledPlugins configuration
- Display plugin ID in readable format (e.g., "schovi@schovi-workflows")
- Show enabled/disabled state with visual indicator (✓ or ✗)
- Highlight disabled plugins differently from enabled ones
- Show total count of enabled vs. disabled plugins

**Render settings in detail panel**
- Display settings in right panel or bottom panel of TUI layout
- Use clear section headers with separators (e.g., "Permissions", "Plugins")
- Format settings as key-value pairs or structured lists
- Apply syntax highlighting or colors for better readability
- Support scrolling for long settings content

**Handle missing or incomplete settings**
- Show "No settings configured" message when settings.json doesn't exist
- Display partial settings if some sections are missing
- Use sensible defaults for missing configuration values
- Indicate which settings are using defaults vs. user-configured

**Support settings for selected folder context**
- Display global settings when no folder selected or at root level
- Future hook for project-specific settings from `.claude/config.json` in project directory
- Clearly indicate whether showing global or project-specific settings
- Compare and highlight differences between global and project settings (future enhancement)

**Optimize settings panel rendering**
- Cache parsed settings to avoid re-reading file on every panel view
- Re-parse settings only when file modification time changes
- Use memoization for formatted settings display
- Handle large settings files (100+ permissions) efficiently

## Visual Design
No visual assets provided. Settings panel layout:

```
╭─ Settings: Global ────────────────────────────╮
│                                               │
│ Permissions (32 total)                        │
│ ├─ Tools                                      │
│ │  ✓ WebFetch                                 │
│ │  ✓ MCP: jetbrains (8 operations)           │
│ ├─ Bash Commands                              │
│ │  ✓ ls, cat, find, grep, rg                 │
│ │  ✓ git (status, log, diff, show)           │
│ │  ✓ gh (pr view, issue list, api)           │
│                                               │
│ Plugins (2 configured)                        │
│ ✓ schovi@schovi-workflows                     │
│ ✗ pb@productboard-ai                          │
│                                               │
│ Status Line                                   │
│ Command: bunx -y ccstatusline@latest          │
│                                               │
╰───────────────────────────────────────────────╯
```

## Existing Code to Leverage

**Settings struct from discovery layer**
- Use parsed Settings struct with permissions, enabledPlugins, statusLine fields
- Access allow, deny, ask arrays from permissions
- Leverage existing JSON parsing logic from discovery module
- Share settings cache across application components

**Lipgloss for panel styling**
- Use Lipgloss borders to create panel frame
- Define styles for section headers, keys, and values
- Apply color coding for enabled/disabled indicators
- Use Lipgloss padding and margins for spacing

**Bubble Tea viewport for scrolling**
- Use `bubbles/viewport` component for scrollable settings content
- Configure viewport dimensions to fit within panel area
- Handle keyboard scrolling (j/k or arrows) when panel has focus
- Show scroll indicators for long settings content

**String formatting for permissions**
- Parse permission strings with regex or string operations
- Extract tool names from patterns like "Bash(command:*)"
- Group related permissions using Go maps or custom grouping logic
- Format nested structures with indentation

**Go text/template for settings rendering**
- Use templates to format settings sections consistently
- Define reusable templates for different setting types
- Render template with settings data on each update
- Cache rendered output for performance

**File watching for settings updates**
- Use `os.Stat()` to check file modification time
- Compare modTime with cached value to detect changes
- Trigger re-parse when settings file updated externally
- Use Bubble Tea tea.Cmd for async file stat operations

## Out of Scope
- Editing settings from within the TUI (read-only display)
- Project-specific `.claude/config.json` parsing (global settings only for MVP)
- Comparing settings between projects side-by-side
- Validating settings for correctness or conflicts
- Suggesting optimal settings configurations
- Exporting settings to file
- Copying settings from one project to another
- Permission usage analytics (which tools are actually used)
- Real-time settings file watching with inotify/fsnotify
- MCP server detailed configuration beyond enabled state
