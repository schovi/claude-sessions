package tree

import (
	"path/filepath"
	"strings"

	"github.com/schovi/claude-sessions/internal/models"
)

// TreeNode represents a node in the directory tree
type TreeNode struct {
	Name         string
	Path         string
	Children     []*TreeNode
	Parent       *TreeNode
	IsExpanded   bool
	SessionCount int
	Depth        int
}

// IsLeaf returns true if the node has no children
func (n *TreeNode) IsLeaf() bool {
	return len(n.Children) == 0
}

// HasSessions returns true if the node has associated sessions
func (n *TreeNode) HasSessions() bool {
	return n.SessionCount > 0
}

// ToggleExpanded toggles the expansion state of the node
func (n *TreeNode) ToggleExpanded() {
	n.IsExpanded = !n.IsExpanded
}

// BuildTree constructs a hierarchical tree from flat project paths
func BuildTree(projects []*models.Project) *TreeNode {
	root := &TreeNode{
		Name:       "",
		Path:       "",
		Children:   []*TreeNode{},
		Parent:     nil,
		IsExpanded: false,
		Depth:      0,
	}

	// Build tree structure from project paths
	for _, project := range projects {
		insertPath(root, project.Path, project.SessionCount)
	}

	// Aggregate session counts up the tree
	aggregateSessionCounts(root)

	return root
}

// insertPath inserts a path into the tree, creating nodes as needed
func insertPath(root *TreeNode, path string, sessionCount int) {
	// Clean and split path into segments
	cleanPath := filepath.Clean(path)
	segments := splitPath(cleanPath)

	if len(segments) == 0 {
		return
	}

	current := root
	currentPath := ""

	// Traverse or create nodes for each segment
	for i, segment := range segments {
		// Build cumulative path
		if i == 0 {
			currentPath = segment
		} else {
			currentPath = filepath.Join(currentPath, segment)
		}

		// Check if child node already exists
		child := findChild(current, segment)
		if child == nil {
			// Create new node
			child = &TreeNode{
				Name:       segment,
				Path:       currentPath,
				Children:   []*TreeNode{},
				Parent:     current,
				IsExpanded: false,
				Depth:      current.Depth + 1,
			}
			current.Children = append(current.Children, child)
		}

		current = child
	}

	// Set session count on leaf node (final segment)
	current.SessionCount = sessionCount
}

// findChild searches for a child node with the given name
func findChild(node *TreeNode, name string) *TreeNode {
	for _, child := range node.Children {
		if child.Name == name {
			return child
		}
	}
	return nil
}

// splitPath splits a file path into its directory segments
func splitPath(path string) []string {
	if path == "" {
		return []string{}
	}

	segments := []string{}

	// Split by separator
	parts := strings.Split(path, string(filepath.Separator))

	for _, part := range parts {
		if part != "" {
			segments = append(segments, part)
		}
	}

	return segments
}

// aggregateSessionCounts recursively aggregates session counts from leaf nodes to parents
func aggregateSessionCounts(node *TreeNode) int {
	if len(node.Children) == 0 {
		// Leaf node - return its session count
		return node.SessionCount
	}

	// Parent node - sum up children's session counts
	totalSessions := 0
	for _, child := range node.Children {
		childSessions := aggregateSessionCounts(child)
		totalSessions += childSessions
	}

	node.SessionCount = totalSessions
	return totalSessions
}

// GetVisibleNodes returns a flattened list of nodes that should be visible based on expansion state
// Skips the root node if it's empty (depth 0 with empty name)
func GetVisibleNodes(root *TreeNode) []*TreeNode {
	visibleNodes := []*TreeNode{}
	collectVisibleNodes(root, &visibleNodes, true)
	return visibleNodes
}

// collectVisibleNodes recursively collects nodes that should be visible
func collectVisibleNodes(node *TreeNode, visibleNodes *[]*TreeNode, isRoot bool) {
	// Skip the root node if it's empty (depth 0 with empty name)
	skipNode := isRoot && node.Depth == 0 && node.Name == ""

	if !skipNode {
		*visibleNodes = append(*visibleNodes, node)
	}

	// Only traverse children if node is expanded (or if this is the root we're skipping)
	if node.IsExpanded || skipNode {
		for _, child := range node.Children {
			collectVisibleNodes(child, visibleNodes, false)
		}
	}
}
