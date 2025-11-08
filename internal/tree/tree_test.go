package tree

import (
	"testing"

	"github.com/schovi/claude-sessions/internal/models"
)

// Test converting flat project paths to tree structure
func TestBuildTreeStructure(t *testing.T) {
	projects := []*models.Project{
		{Path: "/Users/test/work/project-a", SessionCount: 3},
		{Path: "/Users/test/work/project-b", SessionCount: 5},
		{Path: "/Users/test/personal/hobby", SessionCount: 2},
	}

	root := BuildTree(projects)

	if root == nil {
		t.Fatal("Expected root node, got nil")
	}

	// Root should have children
	if len(root.Children) == 0 {
		t.Error("Expected root to have children")
	}

	// Verify basic structure
	if root.Name != "" {
		t.Errorf("Expected root name to be empty, got '%s'", root.Name)
	}
	if root.Path != "" {
		t.Errorf("Expected root path to be empty, got '%s'", root.Path)
	}
}

// Test tree node creation and parent-child relationships
func TestTreeNodeHierarchy(t *testing.T) {
	projects := []*models.Project{
		{Path: "/Users/test/work/project-a", SessionCount: 3},
		{Path: "/Users/test/work/project-b", SessionCount: 5},
	}

	root := BuildTree(projects)

	// Navigate to Users node
	var usersNode *TreeNode
	for _, child := range root.Children {
		if child.Name == "Users" {
			usersNode = child
			break
		}
	}

	if usersNode == nil {
		t.Fatal("Expected to find 'Users' node")
	}

	// Check parent relationship
	if usersNode.Parent != root {
		t.Error("Expected Users node parent to be root")
	}

	// Check depth
	if usersNode.Depth != 1 {
		t.Errorf("Expected Users node depth to be 1, got %d", usersNode.Depth)
	}

	// Navigate deeper
	var testNode *TreeNode
	for _, child := range usersNode.Children {
		if child.Name == "test" {
			testNode = child
			break
		}
	}

	if testNode == nil {
		t.Fatal("Expected to find 'test' node")
	}

	if testNode.Depth != 2 {
		t.Errorf("Expected test node depth to be 2, got %d", testNode.Depth)
	}

	if testNode.Parent != usersNode {
		t.Error("Expected test node parent to be Users node")
	}
}

// Test session count aggregation up the tree
func TestSessionCountAggregation(t *testing.T) {
	projects := []*models.Project{
		{Path: "/Users/test/work/project-a", SessionCount: 3},
		{Path: "/Users/test/work/project-b", SessionCount: 5},
		{Path: "/Users/test/personal/hobby", SessionCount: 2},
	}

	root := BuildTree(projects)

	// Root should have total of all sessions
	expectedTotal := 3 + 5 + 2
	if root.SessionCount != expectedTotal {
		t.Errorf("Expected root session count %d, got %d", expectedTotal, root.SessionCount)
	}

	// Find work node - should have 8 sessions (3 + 5)
	var workNode *TreeNode
	for _, child := range root.Children {
		if child.Name == "Users" {
			for _, grandchild := range child.Children {
				if grandchild.Name == "test" {
					for _, ggchild := range grandchild.Children {
						if ggchild.Name == "work" {
							workNode = ggchild
							break
						}
					}
				}
			}
		}
	}

	if workNode == nil {
		t.Fatal("Expected to find 'work' node")
	}

	if workNode.SessionCount != 8 {
		t.Errorf("Expected work node session count 8, got %d", workNode.SessionCount)
	}

	// Find personal node - should have 2 sessions
	var personalNode *TreeNode
	for _, child := range root.Children {
		if child.Name == "Users" {
			for _, grandchild := range child.Children {
				if grandchild.Name == "test" {
					for _, ggchild := range grandchild.Children {
						if ggchild.Name == "personal" {
							personalNode = ggchild
							break
						}
					}
				}
			}
		}
	}

	if personalNode == nil {
		t.Fatal("Expected to find 'personal' node")
	}

	if personalNode.SessionCount != 2 {
		t.Errorf("Expected personal node session count 2, got %d", personalNode.SessionCount)
	}
}

// Test visible nodes calculation with expand/collapse
func TestGetVisibleNodes(t *testing.T) {
	projects := []*models.Project{
		{Path: "/Users/test/work/project-a", SessionCount: 3},
		{Path: "/Users/test/work/project-b", SessionCount: 5},
		{Path: "/Users/test/personal/hobby", SessionCount: 2},
	}

	root := BuildTree(projects)

	// Initially all nodes collapsed, but root's children are always shown
	// (root is filtered out, but we always traverse its children)
	visibleNodes := GetVisibleNodes(root)
	expectedCount := len(root.Children)
	if len(visibleNodes) != expectedCount {
		t.Errorf("Expected %d visible nodes (root's children) when all collapsed, got %d", expectedCount, len(visibleNodes))
	}

	// Expand first child (Users)
	if len(root.Children) > 0 {
		root.Children[0].IsExpanded = true
		visibleNodes = GetVisibleNodes(root)

		// Should see root's children + Users' children
		expectedCount = len(root.Children) + len(root.Children[0].Children)
		if len(visibleNodes) != expectedCount {
			t.Errorf("Expected %d visible nodes after expanding Users, got %d", expectedCount, len(visibleNodes))
		}
	}

	// Expand all nodes to verify full tree traversal
	expandAll(root)
	visibleNodes = GetVisibleNodes(root)

	// Count should include all nodes except the root (which is filtered out)
	totalNodes := countAllNodes(root) - 1 // Subtract 1 for the root
	if len(visibleNodes) != totalNodes {
		t.Errorf("Expected %d visible nodes when all expanded, got %d", totalNodes, len(visibleNodes))
	}

	// Verify depth is stored correctly in visible nodes
	for _, node := range visibleNodes {
		if node.Depth < 0 {
			t.Errorf("Node %s has invalid depth %d", node.Name, node.Depth)
		}
	}
}

// Test tree node methods
func TestTreeNodeMethods(t *testing.T) {
	// Test leaf node
	leaf := &TreeNode{
		Name:         "project",
		Path:         "/Users/test/project",
		Children:     []*TreeNode{},
		SessionCount: 5,
	}

	if !leaf.IsLeaf() {
		t.Error("Expected leaf node to return true for IsLeaf()")
	}

	if !leaf.HasSessions() {
		t.Error("Expected leaf with sessions to return true for HasSessions()")
	}

	// Test parent node
	parent := &TreeNode{
		Name:         "test",
		Path:         "/Users/test",
		Children:     []*TreeNode{leaf},
		SessionCount: 5,
	}

	if parent.IsLeaf() {
		t.Error("Expected parent node to return false for IsLeaf()")
	}

	if !parent.HasSessions() {
		t.Error("Expected parent with session count to return true for HasSessions()")
	}

	// Test toggle expansion
	if parent.IsExpanded {
		t.Error("Expected node to start collapsed")
	}

	parent.ToggleExpanded()
	if !parent.IsExpanded {
		t.Error("Expected node to be expanded after toggle")
	}

	parent.ToggleExpanded()
	if parent.IsExpanded {
		t.Error("Expected node to be collapsed after second toggle")
	}
}

// Helper function to expand all nodes recursively
func expandAll(node *TreeNode) {
	node.IsExpanded = true
	for _, child := range node.Children {
		expandAll(child)
	}
}

// Helper function to count all nodes in tree
func countAllNodes(node *TreeNode) int {
	count := 1
	for _, child := range node.Children {
		count += countAllNodes(child)
	}
	return count
}
