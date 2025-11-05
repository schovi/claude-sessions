# Task Breakdown: Folder Hierarchy Tree View

## Overview
**Complexity:** Medium
**Total Tasks:** 12 grouped into 3 task groups
**Dependencies:** Session Discovery & Parsing feature

This feature creates an interactive tree view of project directories with keyboard navigation and expand/collapse functionality using Bubble Tea framework.

## Task List

### Task Group 1: Tree Data Structure & Building
**Complexity:** Medium
**Dependencies:** Session Discovery & Parsing

- [x] 1.0 Build tree data structure from session data
  - [x] 1.1 Write 3-5 focused tests for tree building
    - Test converting flat paths to tree structure
    - Test tree node creation and hierarchy
    - Test session count aggregation
    - Skip exhaustive edge case testing
  - [x] 1.2 Define tree node structure
    - Create `TreeNode` struct with fields: name, path, children []*TreeNode, parent *TreeNode, isExpanded bool, sessionCount int, depth int
    - Add methods: `IsLeaf()`, `HasSessions()`, `ToggleExpanded()`
  - [x] 1.3 Implement tree builder from paths
    - Create `BuildTree(projects []*Project) *TreeNode`
    - Parse project paths into directory segments
    - Create tree nodes for each path segment
    - Build parent-child relationships
    - Set session counts on leaf nodes
  - [x] 1.4 Implement tree aggregation logic
    - Aggregate session counts up the tree (parent shows sum of children)
    - Mark nodes that have descendant sessions
    - Handle deep directory structures (10+ levels)
  - [x] 1.5 Create visible nodes calculator
    - Implement `GetVisibleNodes(root *TreeNode) []*TreeNode`
    - Traverse tree and collect only expanded nodes
    - Flatten tree to list for efficient rendering
    - Store depth for indentation calculation
  - [x] 1.6 Ensure tree building tests pass
    - Run ONLY the 3-5 tests written in 1.1
    - Verify tree structure is correct

**Acceptance Criteria:**
- Tree structure correctly represents directory hierarchy
- Session counts aggregated properly
- Visible nodes list updates correctly based on expand/collapse state
- Tests pass for critical tree operations

---

### Task Group 2: Tree Rendering with Lipgloss
**Complexity:** Medium
**Dependencies:** Task Group 1

- [x] 2.0 Implement tree rendering with visual styling
  - [x] 2.1 Write 2-4 focused tests for tree rendering
    - Test rendering tree with proper indentation
    - Test selection highlighting
    - Skip exhaustive visual testing
  - [x] 2.2 Create Lipgloss styles for tree elements
    - Define style for selected node (background color, bold)
    - Define style for folders with sessions (color, badge format)
    - Define style for parent-only folders (muted color)
    - Define style for tree structure characters (│ ├ └ ▶ ▼)
  - [x] 2.3 Implement tree line rendering
    - Create `RenderTreeLines(node *TreeNode, depth int) string`
    - Generate proper indentation based on depth
    - Add tree structure characters (│, ├, └)
    - Handle last child differently (└ vs ├)
  - [x] 2.4 Implement node rendering
    - Create `RenderNode(node *TreeNode, isSelected bool) string`
    - Show expand/collapse indicator (▶ collapsed, ▼ expanded)
    - Display folder name
    - Add session count badge if node has sessions (e.g., "[5]")
    - Apply appropriate styling based on state
  - [x] 2.5 Handle long folder names
    - Truncate names that exceed available width
    - Add ellipsis for truncated names
    - Calculate available width based on terminal size and indentation
  - [x] 2.6 Ensure tree rendering tests pass
    - Run ONLY the 2-4 tests written in 2.1
    - Verify rendering produces expected output

**Acceptance Criteria:**
- Tree renders with proper visual hierarchy
- Selection highlighting works correctly
- Session count badges displayed
- Long names truncated appropriately
- Rendering tests pass

---

### Task Group 3: Bubble Tea Model & Keyboard Navigation
**Complexity:** Medium
**Dependencies:** Task Groups 1, 2

- [x] 3.0 Implement Bubble Tea tree component
  - [x] 3.1 Write 3-5 focused tests for navigation
    - Test keyboard navigation (up, down, expand, collapse)
    - Test selection tracking
    - Test viewport scrolling
    - Skip exhaustive interaction testing
  - [x] 3.2 Create tree Bubble Tea model
    - Define `TreeModel` struct with fields: root *TreeNode, selectedIndex int, visibleNodes []*TreeNode, viewport viewport.Model, width, height int
    - Implement `Init() tea.Cmd` method
    - Set initial expand state (first 2 levels expanded)
  - [x] 3.3 Implement Update method for key handling
    - Handle j/Down: move selection down
    - Handle k/Up: move selection up
    - Handle h/Left: collapse node or move to parent
    - Handle l/Right: expand node
    - Handle Enter/Space: toggle expand/collapse
    - Handle g: jump to top
    - Handle G: jump to bottom
    - Update visible nodes list after expand/collapse
  - [x] 3.4 Implement View method
    - Render all visible nodes using rendering functions from Task Group 2
    - Apply selection highlighting to current node
    - Update viewport content with rendered tree
    - Return viewport view for scrolling support
  - [x] 3.5 Implement viewport scrolling logic
    - Create viewport using `bubbles/viewport`
    - Configure viewport height based on terminal size
    - Ensure selected node is always visible (auto-scroll)
    - Show scroll indicators when content exceeds viewport
    - Center selection when jumping large distances
  - [x] 3.6 Handle window resize events
    - Listen for `tea.WindowSizeMsg`
    - Update model width and height
    - Adjust viewport dimensions
    - Recalculate truncation for long names
  - [x] 3.7 Implement focus state management
    - Add `focused` field to TreeModel
    - Apply focused vs unfocused styling
    - Support focus switching via Tab key message
    - Restore selection when focus returns
  - [x] 3.8 Ensure navigation tests pass
    - Run ONLY the 3-5 tests written in 3.1
    - Verify keyboard navigation works correctly

**Acceptance Criteria:**
- Tree model integrates with Bubble Tea framework
- All keyboard shortcuts work correctly
- Expand/collapse updates visible nodes
- Viewport scrolling keeps selection visible
- Window resize handled gracefully
- Focus state management works
- Navigation tests pass

---

### Task Group 4: Update Project Documentation
**Complexity:** Low
**Dependencies:** Task Groups 1, 2, 3

- [x] 4.0 Update README.md and CLAUDE.md with folder tree view feature
  - [x] 4.1 Update README.md
    - Add "Folder Tree View" to features list with description
    - Add keyboard shortcuts for tree navigation (j/k/h/l, g/G, Enter)
    - Update usage examples to show tree navigation
  - [x] 4.2 Update CLAUDE.md
    - Document TreeNode data structure and its purpose
    - Document tree building algorithm from flat project paths
    - Document Bubble Tea tree component integration
    - Add internal/tree package to package structure section
    - Document vim-like keyboard navigation pattern

**Acceptance Criteria:**
- README.md features list includes folder tree view
- CLAUDE.md documents tree architecture and data structures
- Documentation accurately reflects implemented functionality

---

## Testing Strategy

This feature follows a minimal testing approach:
- **Task Groups 1-3:** Each writes 2-5 focused tests (approximately 8-14 tests total)
- **Focus:** Tree building logic, basic rendering, keyboard navigation
- **Defer:** Mouse interactions, complex animations, exhaustive key combinations

## Execution Order

Recommended implementation sequence:
1. **Task Group 1:** Tree data structure and building (foundation)
2. **Task Group 2:** Tree rendering with Lipgloss (visual output)
3. **Task Group 3:** Bubble Tea integration and navigation (interactivity)

## Integration Points

- **Session Discovery:** Uses `Project` structs from discovery layer
- **Session List:** Selected tree node filters session list
- **Main Layout:** Tree view occupies left panel of TUI

## Notes

- Use `bubbles/viewport` for scrolling support
- Follow Bubble Tea Model-Update-View pattern
- Optimize rendering by only processing visible nodes
- Initially expand first 2 levels for better UX
- Tree structure lines follow standard terminal conventions
- Support deep directory structures efficiently
