package tree

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/schovi/claude-sessions/internal/models"
)

// TestTreeModel_KeyboardNavigation tests up/down navigation
func TestTreeModel_KeyboardNavigation(t *testing.T) {
	// Create sample tree
	projects := []*models.Project{
		{Path: "/Users/test/project1", SessionCount: 5},
		{Path: "/Users/test/project2", SessionCount: 3},
	}

	root := BuildTree(projects)
	model := NewTreeModel(root, 80, 20)

	// Initial state: selectedIndex should be 1 (skips empty root node at index 0)
	if model.selectedIndex != 1 {
		t.Errorf("Expected initial selectedIndex to be 1 (skips root), got %d", model.selectedIndex)
	}

	// Move down
	model, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	if model.selectedIndex != 2 {
		t.Errorf("Expected selectedIndex to be 2 after 'j', got %d", model.selectedIndex)
	}

	// Move down again
	model, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	if model.selectedIndex != 3 {
		t.Errorf("Expected selectedIndex to be 3 after second 'j', got %d", model.selectedIndex)
	}

	// Move up
	model, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}})
	if model.selectedIndex != 2 {
		t.Errorf("Expected selectedIndex to be 2 after 'k', got %d", model.selectedIndex)
	}

	// Test arrow keys
	model, _ = model.Update(tea.KeyMsg{Type: tea.KeyDown})
	if model.selectedIndex != 3 {
		t.Errorf("Expected selectedIndex to be 3 after Down arrow, got %d", model.selectedIndex)
	}

	model, _ = model.Update(tea.KeyMsg{Type: tea.KeyUp})
	if model.selectedIndex != 2 {
		t.Errorf("Expected selectedIndex to be 2 after Up arrow, got %d", model.selectedIndex)
	}
}

// TestTreeModel_ExpandCollapse tests expand/collapse functionality
func TestTreeModel_ExpandCollapse(t *testing.T) {
	// Create sample tree
	projects := []*models.Project{
		{Path: "/Users/test/project1", SessionCount: 5},
		{Path: "/Users/test/project2", SessionCount: 3},
	}

	root := BuildTree(projects)
	model := NewTreeModel(root, 80, 20)

	// Initial state: first 2 levels should be expanded
	initialVisibleCount := len(model.visibleNodes)
	if initialVisibleCount < 2 {
		t.Errorf("Expected at least 2 visible nodes after initialization, got %d", initialVisibleCount)
	}

	// Find first expandable node (Users)
	usersIndex := -1
	for i, node := range model.visibleNodes {
		if node.Name == "Users" && !node.IsLeaf() {
			usersIndex = i
			break
		}
	}

	if usersIndex == -1 {
		t.Fatal("Could not find 'Users' node in visible nodes")
	}

	// Move to Users node
	model.selectedIndex = usersIndex
	usersNode := model.visibleNodes[usersIndex]

	// Collapse using 'h' key
	if usersNode.IsExpanded {
		model, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'h'}})
		if model.visibleNodes[usersIndex].IsExpanded {
			t.Error("Expected 'Users' node to be collapsed after 'h' key")
		}

		// Check that visible nodes count decreased
		if len(model.visibleNodes) >= initialVisibleCount {
			t.Errorf("Expected fewer visible nodes after collapse, got %d (was %d)", len(model.visibleNodes), initialVisibleCount)
		}
	}

	// Expand using 'l' key
	model, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'l'}})
	if !model.visibleNodes[usersIndex].IsExpanded {
		t.Error("Expected 'Users' node to be expanded after 'l' key")
	}

	// Toggle with Enter key
	model, _ = model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if model.visibleNodes[usersIndex].IsExpanded {
		t.Error("Expected 'Users' node to be collapsed after Enter key")
	}

	// Toggle with Space key
	model, _ = model.Update(tea.KeyMsg{Type: tea.KeySpace})
	if !model.visibleNodes[usersIndex].IsExpanded {
		t.Error("Expected 'Users' node to be expanded after Space key")
	}
}

// TestTreeModel_JumpToTopBottom tests g/G navigation
func TestTreeModel_JumpToTopBottom(t *testing.T) {
	// Create sample tree
	projects := []*models.Project{
		{Path: "/Users/test/project1", SessionCount: 5},
		{Path: "/Users/test/project2", SessionCount: 3},
		{Path: "/Users/test/project3", SessionCount: 2},
	}

	root := BuildTree(projects)
	model := NewTreeModel(root, 80, 20)

	// Move to middle
	model.selectedIndex = 2

	// Jump to top with 'g'
	model, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'g'}})
	// Should jump to index 1 (skips empty root at index 0)
	if model.selectedIndex != 1 {
		t.Errorf("Expected selectedIndex to be 1 after 'g' (skips root), got %d", model.selectedIndex)
	}

	// Jump to bottom with 'G'
	model, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'G'}})
	if model.selectedIndex != len(model.visibleNodes)-1 {
		t.Errorf("Expected selectedIndex to be %d after 'G', got %d", len(model.visibleNodes)-1, model.selectedIndex)
	}
}

// TestTreeModel_SelectionTracking tests that selection is properly maintained
func TestTreeModel_SelectionTracking(t *testing.T) {
	// Create sample tree
	projects := []*models.Project{
		{Path: "/Users/test/project1", SessionCount: 5},
		{Path: "/Users/test/project2", SessionCount: 3},
	}

	root := BuildTree(projects)
	model := NewTreeModel(root, 80, 20)

	// Navigate and check selection is within bounds
	for i := 0; i < 10; i++ {
		model, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})

		if model.selectedIndex < 0 {
			t.Errorf("selectedIndex went negative: %d", model.selectedIndex)
		}

		if model.selectedIndex >= len(model.visibleNodes) {
			t.Errorf("selectedIndex %d exceeds visible nodes count %d", model.selectedIndex, len(model.visibleNodes))
		}
	}

	// Navigate up beyond bounds
	for i := 0; i < 20; i++ {
		model, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}})

		if model.selectedIndex < 0 {
			t.Errorf("selectedIndex went negative: %d", model.selectedIndex)
		}
	}

	// Should be at top (index 1, skips empty root at index 0)
	if model.selectedIndex != 1 {
		t.Errorf("Expected selectedIndex to be 1 after navigating up beyond bounds (skips root), got %d", model.selectedIndex)
	}
}

// TestTreeModel_ViewportScrolling tests that viewport scrolls to keep selection visible
func TestTreeModel_ViewportScrolling(t *testing.T) {
	// Create tree with many nodes
	projects := []*models.Project{
		{Path: "/Users/test/project1", SessionCount: 1},
		{Path: "/Users/test/project2", SessionCount: 2},
		{Path: "/Users/test/project3", SessionCount: 3},
		{Path: "/Users/test/project4", SessionCount: 4},
		{Path: "/Users/test/project5", SessionCount: 5},
		{Path: "/Users/other/project6", SessionCount: 6},
		{Path: "/Users/other/project7", SessionCount: 7},
	}

	root := BuildTree(projects)
	// Small viewport height to force scrolling
	model := NewTreeModel(root, 80, 5)

	// Jump to bottom
	model, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'G'}})

	// Check that viewport has scrolled (yOffset should be > 0)
	if model.viewport.YOffset == 0 && len(model.visibleNodes) > 5 {
		t.Error("Expected viewport to scroll when jumping to bottom of large tree")
	}

	// Jump back to top
	model, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'g'}})

	// Check that viewport scrolled back to top
	// YOffset should be 1 because we skip the root node (selectedIndex = 1)
	if model.viewport.YOffset != 1 {
		t.Errorf("Expected viewport yOffset to be 1 after jumping to top (skips root), got %d", model.viewport.YOffset)
	}
}

// TestTreeModel_WindowResize tests window resize handling
func TestTreeModel_WindowResize(t *testing.T) {
	projects := []*models.Project{
		{Path: "/Users/test/project1", SessionCount: 5},
	}

	root := BuildTree(projects)
	model := NewTreeModel(root, 80, 20)

	initialWidth := model.width
	initialHeight := model.height

	// Send window resize message
	newWidth := 100
	newHeight := 30
	model, _ = model.Update(tea.WindowSizeMsg{Width: newWidth, Height: newHeight})

	if model.width != newWidth {
		t.Errorf("Expected width to be %d after resize, got %d", newWidth, model.width)
	}

	if model.height != newHeight {
		t.Errorf("Expected height to be %d after resize, got %d", newHeight, model.height)
	}

	if model.width == initialWidth {
		t.Error("Width should have changed after resize")
	}

	if model.height == initialHeight {
		t.Error("Height should have changed after resize")
	}

	// Verify viewport dimensions updated
	if model.viewport.Width != newWidth {
		t.Errorf("Expected viewport width to be %d, got %d", newWidth, model.viewport.Width)
	}
}

// TestTreeModel_FocusState tests focus state management
func TestTreeModel_FocusState(t *testing.T) {
	projects := []*models.Project{
		{Path: "/Users/test/project1", SessionCount: 5},
	}

	root := BuildTree(projects)
	model := NewTreeModel(root, 80, 20)

	// Initial state should be focused
	if !model.focused {
		t.Error("Expected model to be focused initially")
	}

	// Tab should toggle focus (for now, just test the field)
	model, _ = model.Update(tea.KeyMsg{Type: tea.KeyTab})

	// Note: Tab handling will be implemented to send a custom message for panel switching
	// For now, just verify the model still functions

	// Unfocus manually for testing
	model.focused = false

	// Verify view still renders when unfocused
	view := model.View()
	if view == "" {
		t.Error("Expected non-empty view even when unfocused")
	}

	// Check that view contains content
	if !strings.Contains(view, "Users") && !strings.Contains(view, "test") {
		t.Error("Expected view to contain tree nodes")
	}
}
