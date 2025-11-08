package tree

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/bubbles/viewport"
)

// TreeModel implements the Bubble Tea model for interactive tree navigation
type TreeModel struct {
	root          *TreeNode
	selectedIndex int
	visibleNodes  []*TreeNode
	viewport      viewport.Model
	width         int
	height        int
	focused       bool
}

// NewTreeModel creates a new TreeModel with the given root node and dimensions
func NewTreeModel(root *TreeNode, width, height int) TreeModel {
	// Initialize viewport
	vp := viewport.New(width, height)
	vp.MouseWheelEnabled = false

	model := TreeModel{
		root:          root,
		selectedIndex: 0,
		visibleNodes:  []*TreeNode{},
		viewport:      vp,
		width:         width,
		height:        height,
		focused:       true,
	}

	// Set initial expand state: first 3 levels expanded (root, Users, schovi)
	expandFirstThreeLevels(root)

	// Calculate initial visible nodes
	model.visibleNodes = GetVisibleNodes(root)

	// Skip root node in initial selection if it's empty
	if len(model.visibleNodes) > 0 && model.visibleNodes[0].Depth == 0 && model.visibleNodes[0].Name == "" {
		model.selectedIndex = 1
	}

	// Update viewport content
	model.updateViewportContent()

	return model
}

// Init implements tea.Model interface
func (m TreeModel) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model interface
func (m TreeModel) Update(msg tea.Msg) (TreeModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKeyPress(msg)

	case tea.WindowSizeMsg:
		// Update dimensions
		m.width = msg.Width
		m.height = msg.Height

		// Update viewport dimensions
		m.viewport.Width = msg.Width
		m.viewport.Height = msg.Height

		// Re-render content with new width
		m.updateViewportContent()

		return m, nil
	}

	return m, nil
}

// View implements tea.Model interface
func (m TreeModel) View() string {
	// Update viewport content before rendering
	m.updateViewportContent()

	// Return viewport view which handles scrolling
	return m.viewport.View()
}

// handleKeyPress processes keyboard input
func (m TreeModel) handleKeyPress(msg tea.KeyMsg) (TreeModel, tea.Cmd) {
	// Handle navigation keys
	switch msg.Type {
	case tea.KeyRunes:
		switch string(msg.Runes) {
		case "j":
			// Move selection down
			m.moveSelectionDown()
			m.ensureSelectionVisible()
			return m, nil

		case "k":
			// Move selection up
			m.moveSelectionUp()
			m.ensureSelectionVisible()
			return m, nil

		case "h":
			// Collapse node or move to parent
			m.collapseOrMoveToParent()
			return m, nil

		case "l":
			// Expand node
			m.expandNode()
			return m, nil

		case "g":
			// Jump to top
			m.jumpToTop()
			return m, nil

		case "G":
			// Jump to bottom
			m.jumpToBottom()
			return m, nil
		}

	case tea.KeyDown:
		// Move selection down
		m.moveSelectionDown()
		m.ensureSelectionVisible()
		return m, nil

	case tea.KeyUp:
		// Move selection up
		m.moveSelectionUp()
		m.ensureSelectionVisible()
		return m, nil

	case tea.KeyLeft:
		// Collapse node or move to parent
		m.collapseOrMoveToParent()
		return m, nil

	case tea.KeyRight:
		// Expand node
		m.expandNode()
		return m, nil

	case tea.KeyEnter, tea.KeySpace:
		// Toggle expand/collapse
		m.toggleExpanded()
		return m, nil

	case tea.KeyTab:
		// Tab key for focus switching (prepare for future panel integration)
		// For now, just toggle focused state
		m.focused = !m.focused
		return m, nil
	}

	return m, nil
}

// moveSelectionDown moves the selection to the next visible node
func (m *TreeModel) moveSelectionDown() {
	if m.selectedIndex < len(m.visibleNodes)-1 {
		m.selectedIndex++
	}
}

// moveSelectionUp moves the selection to the previous visible node
func (m *TreeModel) moveSelectionUp() {
	if m.selectedIndex > 0 {
		m.selectedIndex--

		// Skip root node if it's empty
		if m.selectedIndex == 0 && len(m.visibleNodes) > 0 {
			if m.visibleNodes[0].Depth == 0 && m.visibleNodes[0].Name == "" {
				m.selectedIndex = 1 // Stay at first real node
			}
		}
	}
}

// collapseOrMoveToParent collapses current node if expanded, otherwise moves to parent
func (m *TreeModel) collapseOrMoveToParent() {
	if m.selectedIndex >= len(m.visibleNodes) {
		return
	}

	selectedNode := m.visibleNodes[m.selectedIndex]

	// If node is expanded, collapse it
	if selectedNode.IsExpanded {
		selectedNode.ToggleExpanded()
		m.visibleNodes = GetVisibleNodes(m.root)
		m.ensureSelectionInBounds()
		return
	}

	// Otherwise, move to parent if it exists
	if selectedNode.Parent != nil {
		// Find parent in visible nodes
		for i, node := range m.visibleNodes {
			if node == selectedNode.Parent {
				m.selectedIndex = i
				m.ensureSelectionVisible()
				return
			}
		}
	}
}

// expandNode expands the currently selected node if it's not a leaf
func (m *TreeModel) expandNode() {
	if m.selectedIndex >= len(m.visibleNodes) {
		return
	}

	selectedNode := m.visibleNodes[m.selectedIndex]

	// Only expand if node has children and is not already expanded
	if !selectedNode.IsLeaf() && !selectedNode.IsExpanded {
		selectedNode.ToggleExpanded()
		m.visibleNodes = GetVisibleNodes(m.root)
	}
}

// toggleExpanded toggles the expand/collapse state of the selected node
func (m *TreeModel) toggleExpanded() {
	if m.selectedIndex >= len(m.visibleNodes) {
		return
	}

	selectedNode := m.visibleNodes[m.selectedIndex]

	// Only toggle if node has children
	if !selectedNode.IsLeaf() {
		selectedNode.ToggleExpanded()
		m.visibleNodes = GetVisibleNodes(m.root)
		m.ensureSelectionInBounds()
	}
}

// jumpToTop moves selection to the first visible node
func (m *TreeModel) jumpToTop() {
	m.selectedIndex = 0

	// Skip root node if it's empty
	if len(m.visibleNodes) > 0 && m.visibleNodes[0].Depth == 0 && m.visibleNodes[0].Name == "" {
		m.selectedIndex = 1
	}

	m.ensureSelectionVisible()
}

// jumpToBottom moves selection to the last visible node
func (m *TreeModel) jumpToBottom() {
	if len(m.visibleNodes) > 0 {
		m.selectedIndex = len(m.visibleNodes) - 1
		m.ensureSelectionVisible()
	}
}

// ensureSelectionInBounds ensures selectedIndex is within valid range
func (m *TreeModel) ensureSelectionInBounds() {
	if m.selectedIndex < 0 {
		m.selectedIndex = 0
	}
	if m.selectedIndex >= len(m.visibleNodes) {
		m.selectedIndex = len(m.visibleNodes) - 1
	}
	if m.selectedIndex < 0 {
		m.selectedIndex = 0
	}
}

// ensureSelectionVisible scrolls viewport to keep selection visible
func (m *TreeModel) ensureSelectionVisible() {
	if len(m.visibleNodes) == 0 {
		return
	}

	// Calculate the line number of the selected node
	// (accounting for root node being skipped in rendering)
	lineNumber := m.selectedIndex
	if m.root.Name == "" && m.root.Depth == 0 {
		// Root is not rendered, so no adjustment needed
		lineNumber = m.selectedIndex
	}

	// Get viewport dimensions
	viewportHeight := m.viewport.Height
	currentOffset := m.viewport.YOffset

	// Check if selection is above viewport
	if lineNumber < currentOffset {
		m.viewport.YOffset = lineNumber
		return
	}

	// Check if selection is below viewport
	if lineNumber >= currentOffset+viewportHeight {
		m.viewport.YOffset = lineNumber - viewportHeight + 1
		return
	}

	// For large jumps (g/G), center the selection
	if lineNumber == 0 || lineNumber == len(m.visibleNodes)-1 {
		if lineNumber == 0 {
			m.viewport.YOffset = 0
		} else {
			// Center bottom selection if possible
			centerOffset := lineNumber - viewportHeight/2
			if centerOffset < 0 {
				centerOffset = 0
			}
			maxOffset := len(m.visibleNodes) - viewportHeight
			if maxOffset < 0 {
				maxOffset = 0
			}
			if centerOffset > maxOffset {
				centerOffset = maxOffset
			}
			m.viewport.YOffset = centerOffset
		}
	}
}

// updateViewportContent renders the tree and updates viewport content
func (m *TreeModel) updateViewportContent() {
	// Get selected node (accounting for bounds)
	var selectedNode *TreeNode
	if m.selectedIndex >= 0 && m.selectedIndex < len(m.visibleNodes) {
		selectedNode = m.visibleNodes[m.selectedIndex]
	}

	// Render tree with current selection
	content := RenderTree(m.root, selectedNode, m.width)

	// Apply focused/unfocused styling if needed
	if !m.focused {
		// For unfocused state, we could dim the content
		// For now, just render normally
	}

	// Update viewport content
	m.viewport.SetContent(content)
}

// expandFirstThreeLevels recursively expands the first three levels of the tree
func expandFirstThreeLevels(node *TreeNode) {
	if node.Depth < 3 {
		node.IsExpanded = true
		for _, child := range node.Children {
			expandFirstThreeLevels(child)
		}
	}
}

// GetSelectedNode returns the currently selected node
func (m *TreeModel) GetSelectedNode() *TreeNode {
	if m.selectedIndex >= 0 && m.selectedIndex < len(m.visibleNodes) {
		return m.visibleNodes[m.selectedIndex]
	}
	return nil
}

// SetFocused sets the focus state of the tree model
func (m *TreeModel) SetFocused(focused bool) {
	m.focused = focused
}

// IsFocused returns the current focus state
func (m *TreeModel) IsFocused() bool {
	return m.focused
}
