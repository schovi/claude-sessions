# Specification: Folder Hierarchy Tree View

## Goal
Display project directories in an interactive tree structure showing which folders have Claude sessions, allowing keyboard-driven navigation and expand/collapse functionality.

## User Stories
- As a multi-project developer, I want to see a hierarchical tree of my projects so that I can quickly understand my workspace structure
- As a user, I want to navigate the tree with vim-like keybindings so that I can efficiently move between projects

## Specific Requirements

**Build folder tree structure from session data**
- Convert flat list of project paths from session discovery into hierarchical tree structure
- Create tree nodes for each directory segment in project paths
- Mark leaf nodes that contain actual Claude sessions
- Mark nodes that have descendant directories with sessions but no sessions themselves
- Handle deep directory structures efficiently (10+ levels deep)
- Preserve project path information at leaf nodes for session lookup

**Render tree in TUI with visual indicators**
- Use Bubble Tea's tree component or custom tree rendering with Lipgloss styling
- Display folder names with indentation showing hierarchy level
- Show expand/collapse indicators (▶ collapsed, ▼ expanded) before expandable nodes
- Show session count badge next to folders with sessions (e.g., "project-name [5]")
- Highlight currently selected folder with background color or bold text
- Use different colors/icons for folders with sessions vs. parent-only folders
- Render tree lines (│ ├ └) for clear visual hierarchy
- Handle long folder names with truncation and tooltip on selection

**Implement keyboard navigation**
- j or Down arrow: move selection down to next visible node
- k or Up arrow: move selection up to previous visible node
- h or Left arrow: collapse current node if expanded, or move to parent if collapsed
- l or Right arrow: expand current node if collapsed
- Enter or Space: toggle expand/collapse on current node
- g: jump to top of tree (first node)
- G: jump to bottom of tree (last visible node)
- /: activate search mode to filter tree by folder name
- Esc: clear search and return to full tree view

**Expand and collapse folder nodes**
- Maintain expand/collapse state for each node in tree model
- Initially collapse all nodes except first 2 levels for overview
- When expanding node, reveal immediate children only (not grandchildren)
- When collapsing node, hide all descendants
- Preserve expand/collapse state when navigating to different nodes
- Animate expand/collapse with smooth transitions if terminal supports it

**Track selection state and focus**
- Maintain currently selected node in model
- Ensure selected node is always visible (scroll if needed)
- Provide visual distinction between focused tree panel and unfocused state
- Support focus switching to other panels (session list, details) via Tab key
- Restore selection when returning focus to tree panel

**Handle tree viewport and scrolling**
- Display tree within fixed viewport height (respect terminal size)
- Implement smooth scrolling when navigating beyond visible area
- Show scroll indicators when more content exists above/below viewport
- Center selected item in viewport when jumping large distances
- Handle terminal resize events and adjust viewport accordingly

**Optimize rendering performance**
- Only render visible nodes within viewport (virtual scrolling for large trees)
- Batch tree updates to avoid flickering during rapid navigation
- Use efficient data structure for O(1) node lookup during rendering
- Memoize tree line rendering for nodes that haven't changed

## Visual Design
No visual assets provided. Design follows terminal tree conventions:

```
▼ Users/schovi
  ▶ work
    ▼ productboard
      ▶ ai-toolkit [12]
      ▶ pb-backend [8]
      ▶ pb-frontend [5]
    ▼ personal
      ▶ claude-sessions [3]
```

## Existing Code to Leverage

**Bubble Tea tree component from Bubbles library**
- Use `bubbles/tree` package if available for built-in tree view
- Leverage Bubble Tea's Model-Update-View pattern for state management
- Implement tree as a Bubble Tea model with Init, Update, View methods
- Handle key messages in Update method for navigation
- Return tree rendering string from View method

**Lipgloss for styling tree elements**
- Define consistent color scheme using Lipgloss styles (selected, folder, leaf)
- Use Lipgloss borders and padding for tree structure
- Apply conditional styling based on node state (expanded, selected, has sessions)
- Create reusable style constants for maintainability

**Go data structures for tree representation**
- Define TreeNode struct with: name, path, children []*TreeNode, isExpanded, sessionCount, parent *TreeNode
- Use pointers for efficient parent/child navigation
- Maintain flat list of visible nodes for O(1) selection movement
- Use map[string]*TreeNode for quick path lookups

**Path manipulation for tree building**
- Use `filepath.Split()` to break paths into directory segments
- Use `filepath.Dir()` to navigate up directory hierarchy
- Use `filepath.Join()` to construct full paths from tree position
- Handle cross-platform path separators with `filepath.Separator`

**Bubble Tea viewport for scrolling**
- Use `bubbles/viewport` component for scrollable tree display
- Configure viewport height based on terminal size from tea.WindowSizeMsg
- Update viewport content on each tree state change
- Handle viewport scroll position to keep selection visible

## Out of Scope
- Mouse-based tree interaction (keyboard only for MVP)
- Drag and drop operations on tree nodes
- Context menu on right-click
- Tree node icons beyond basic expand/collapse indicators
- Folder renaming or manipulation from tree view
- Displaying file counts beyond session counts
- Multi-selection of tree nodes
- Tree bookmarks or favorites
- Customizable tree rendering styles (use defaults)
- Persistent tree state across application restarts
