package tree

import (
	"fmt"
	"strings"
	"testing"

	"github.com/schovi/claude-sessions/internal/models"
)

// Test rendering tree with proper indentation
func TestRenderTreeWithIndentation(t *testing.T) {
	projects := []*models.Project{
		{Path: "/Users/test/work/project-a", SessionCount: 3},
		{Path: "/Users/test/work/project-b", SessionCount: 5},
		{Path: "/Users/test/personal/hobby", SessionCount: 2},
	}

	root := BuildTree(projects)

	// Expand first few levels to see structure
	root.IsExpanded = true
	if len(root.Children) > 0 {
		root.Children[0].IsExpanded = true // Users
		if len(root.Children[0].Children) > 0 {
			root.Children[0].Children[0].IsExpanded = true // test
		}
	}

	// Render with reasonable width
	output := RenderTree(root, nil, 80)

	// Verify output is not empty
	if output == "" {
		t.Error("Expected non-empty output")
	}

	// Verify output contains folder names
	if !strings.Contains(output, "Users") {
		t.Error("Expected output to contain 'Users'")
	}
	if !strings.Contains(output, "test") {
		t.Error("Expected output to contain 'test'")
	}

	// Verify output has multiple lines (hierarchy)
	lines := strings.Split(output, "\n")
	if len(lines) < 2 {
		t.Errorf("Expected multiple lines in output, got %d", len(lines))
	}

	// Verify indentation exists (tree chars or spaces)
	hasIndentation := false
	for _, line := range lines {
		stripped := stripAnsiCodes(line)
		if strings.Contains(stripped, "├") || strings.Contains(stripped, "└") || strings.Contains(stripped, "│") {
			hasIndentation = true
			break
		}
	}
	if !hasIndentation {
		t.Error("Expected tree structure characters in output")
	}
}

// Test selection highlighting
func TestRenderTreeWithSelection(t *testing.T) {
	projects := []*models.Project{
		{Path: "/Users/test/work/project-a", SessionCount: 3},
		{Path: "/Users/test/work/project-b", SessionCount: 5},
	}

	root := BuildTree(projects)
	root.IsExpanded = true

	// Get a node to select
	var selectedNode *TreeNode
	if len(root.Children) > 0 {
		selectedNode = root.Children[0] // Select "Users"
		selectedNode.IsExpanded = true
	}

	if selectedNode == nil {
		t.Fatal("Could not find node to select")
	}

	// Render with selection
	outputWithSelection := RenderTree(root, selectedNode, 80)

	// Render without selection
	outputWithoutSelection := RenderTree(root, nil, 80)

	// Debug: print both outputs
	fmt.Printf("Output with selection:\n%q\n", outputWithSelection)
	fmt.Printf("Output without selection:\n%q\n", outputWithoutSelection)

	// Outputs should be different
	if outputWithSelection == outputWithoutSelection {
		t.Error("Expected different output with and without selection")
	}

	// With selection should contain ANSI codes for styling
	if !strings.Contains(outputWithSelection, "\x1b[") {
		t.Error("Expected ANSI codes in output with selection")
	}
}

// Test rendering with session count badges
func TestRenderNodeWithSessionBadge(t *testing.T) {
	// Create a node with sessions
	node := &TreeNode{
		Name:         "project-a",
		Path:         "/Users/test/project-a",
		Children:     []*TreeNode{},
		SessionCount: 5,
		Depth:        1,
		Parent: &TreeNode{
			Name:     "",
			Path:     "",
			Children: []*TreeNode{},
			Depth:    0,
		},
	}

	// Link node to parent
	node.Parent.Children = []*TreeNode{node}

	// Render node
	output := RenderNode(node, false, 80)
	stripped := stripAnsiCodes(output)

	// Verify badge is present
	if !strings.Contains(stripped, "[5]") {
		t.Errorf("Expected session badge '[5]' in output, got: %s", stripped)
	}

	// Verify node name is present
	if !strings.Contains(stripped, "project-a") {
		t.Errorf("Expected node name 'project-a' in output, got: %s", stripped)
	}
}

// Test long folder name truncation
func TestRenderNodeTruncation(t *testing.T) {
	// Create a node with a very long name
	longName := "this-is-a-very-long-folder-name-that-should-be-truncated"
	node := &TreeNode{
		Name:         longName,
		Path:         "/Users/test/" + longName,
		Children:     []*TreeNode{},
		SessionCount: 3,
		Depth:        1,
		Parent: &TreeNode{
			Name:     "",
			Path:     "",
			Children: []*TreeNode{},
			Depth:    0,
		},
	}

	// Link node to parent
	node.Parent.Children = []*TreeNode{node}

	// Render with limited width
	output := RenderNode(node, false, 30)
	stripped := stripAnsiCodes(output)

	// Verify output doesn't exceed width (accounting for tree chars and badge)
	if len(stripped) > 35 { // Allow some buffer for tree chars
		t.Errorf("Expected output to be truncated, got length %d: %s", len(stripped), stripped)
	}

	// Verify ellipsis is present when truncated
	if strings.Contains(stripped, "...") {
		// Good - name was truncated
	} else if len(stripped) > 30 {
		t.Error("Expected ellipsis in truncated output")
	}
}

// TestTreeRenderingConsistency tests that tree rendering produces clean, consistent output
// This reproduces the actual user's tree structure to catch rendering bugs
func TestTreeRenderingConsistency(t *testing.T) {
	// Build a realistic tree structure similar to what the user sees
	root := &TreeNode{
		Name:       "",
		Path:       "",
		Depth:      0,
		IsExpanded: true,
		Children:   []*TreeNode{},
	}

	users := &TreeNode{
		Name:       "Users",
		Path:       "/Users",
		Depth:      1,
		IsExpanded: true,
		Parent:     root,
		Children:   []*TreeNode{},
	}
	root.Children = append(root.Children, users)

	schovi := &TreeNode{
		Name:       "schovi",
		Path:       "/Users/schovi",
		Depth:      2,
		IsExpanded: true,
		Parent:     users,
		Children:   []*TreeNode{},
	}
	users.Children = append(users.Children, schovi)

	// Add .config as first child
	config := &TreeNode{
		Name:         ".config",
		Path:         "/Users/schovi/.config",
		Depth:        3,
		IsExpanded:   false,
		Parent:       schovi,
		Children:     []*TreeNode{},
		SessionCount: 1,
	}
	schovi.Children = append(schovi.Children, config)

	// Add work as second child (expanded)
	work := &TreeNode{
		Name:       "work",
		Path:       "/Users/schovi/work",
		Depth:      3,
		IsExpanded: true,
		Parent:     schovi,
		Children:   []*TreeNode{},
	}
	schovi.Children = append(schovi.Children, work)

	// Add children under work
	activejob := &TreeNode{
		Name:         "activejob-temporal-2",
		Path:         "/Users/schovi/work/activejob-temporal-2",
		Depth:        4,
		IsExpanded:   false,
		Parent:       work,
		Children:     []*TreeNode{},
		SessionCount: 2,
	}
	work.Children = append(work.Children, activejob)

	gameoflife := &TreeNode{
		Name:         "gameoflife",
		Path:         "/Users/schovi/work/gameoflife",
		Depth:        4,
		IsExpanded:   false,
		Parent:       work,
		Children:     []*TreeNode{},
		SessionCount: 1,
	}
	work.Children = append(work.Children, gameoflife)

	// Add productboard as third child under schovi
	productboard := &TreeNode{
		Name:       "productboard",
		Path:       "/Users/schovi/productboard",
		Depth:      3,
		IsExpanded: true,
		Parent:     schovi,
		Children:   []*TreeNode{},
	}
	schovi.Children = append(schovi.Children, productboard)

	pbArch := &TreeNode{
		Name:         "pb-architecture",
		Path:         "/Users/schovi/productboard/pb-architecture",
		Depth:        4,
		IsExpanded:   false,
		Parent:       productboard,
		Children:     []*TreeNode{},
		SessionCount: 3,
	}
	productboard.Children = append(productboard.Children, pbArch)

	// Render the tree
	output := RenderTree(root, nil, 120)
	lines := strings.Split(output, "\n")

	t.Logf("Rendered tree output:\n%s\n", output)

	// Verify output doesn't have rendering issues
	for i, line := range lines {
		stripped := stripAnsiCodes(line)

		t.Logf("Line %d: %q (stripped: %q)", i, line, stripped)

		// Check 1: No blank lines (lines with only whitespace/tree chars)
		trimmed := strings.TrimSpace(stripped)
		if trimmed == "" || trimmed == "│" {
			t.Errorf("Line %d is blank or contains only tree characters: %q (stripped: %q)", i, line, stripped)
		}

		// Check 2: No double vertical bars (│ │) - this indicates wrong indentation
		if strings.Contains(stripped, "│ │") {
			t.Errorf("Line %d contains double vertical bars (wrong indentation): %q", i, stripped)
		}

		// Check 3: Every line should have a node name (after tree chars and expand indicator)
		// Valid structure: [tree chars] [expand indicator] [node name]
		hasNodeName := strings.Contains(stripped, "Users") ||
			strings.Contains(stripped, "schovi") ||
			strings.Contains(stripped, ".config") ||
			strings.Contains(stripped, "work") ||
			strings.Contains(stripped, "activejob") ||
			strings.Contains(stripped, "gameoflife") ||
			strings.Contains(stripped, "productboard") ||
			strings.Contains(stripped, "pb-architecture")

		if !hasNodeName {
			t.Errorf("Line %d doesn't contain a node name: %q", i, stripped)
		}
	}

	// Expected structure (without ANSI codes):
	// └ ▼ Users
	//   └ ▼ schovi
	//     ├   .config [1]
	//     ├ ▼ work
	//     │ ├   activejob-temporal-2 [2]
	//     │ └   gameoflife [1]
	//     └ ▼ productboard
	//       └   pb-architecture [3]

	// Verify specific patterns
	expectedPatterns := []string{
		"└ ▼ Users",
		"└ ▼ schovi",
		"├   .config",
		"├ ▼ work",
		"│ ├   activejob-temporal-2",
		"│ └   gameoflife",
		"└ ▼ productboard",
		"└   pb-architecture",
	}

	for _, pattern := range expectedPatterns {
		found := false
		for _, line := range lines {
			stripped := stripAnsiCodes(line)
			if strings.Contains(stripped, pattern) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected pattern not found: %q\nFull output:\n%s", pattern, output)
		}
	}
}

// TestIsLastChildOfParent tests the helper function
func TestIsLastChildOfParent(t *testing.T) {
	parent := &TreeNode{
		Name:     "parent",
		Children: []*TreeNode{},
	}

	child1 := &TreeNode{
		Name:   "child1",
		Parent: parent,
	}
	child2 := &TreeNode{
		Name:   "child2",
		Parent: parent,
	}
	child3 := &TreeNode{
		Name:   "child3",
		Parent: parent,
	}

	parent.Children = []*TreeNode{child1, child2, child3}

	if isLastChildOfParent(child1) {
		t.Error("child1 should not be last child")
	}
	if isLastChildOfParent(child2) {
		t.Error("child2 should not be last child")
	}
	if !isLastChildOfParent(child3) {
		t.Error("child3 should be last child")
	}

	// Test node with no parent
	rootNode := &TreeNode{
		Name:   "root",
		Parent: nil,
	}
	if !isLastChildOfParent(rootNode) {
		t.Error("Root node should be considered last child")
	}
}

// TestGetAncestors tests the ancestor chain calculation
func TestGetAncestors(t *testing.T) {
	// Build chain: root -> a -> b -> c
	root := &TreeNode{Name: "root", Depth: 0}
	a := &TreeNode{Name: "a", Depth: 1, Parent: root}
	b := &TreeNode{Name: "b", Depth: 2, Parent: a}
	c := &TreeNode{Name: "c", Depth: 3, Parent: b}

	root.Children = []*TreeNode{a}
	a.Children = []*TreeNode{b}
	b.Children = []*TreeNode{c}

	ancestors := getAncestors(c)

	expectedNames := []string{"root", "a", "b", "c"}
	if len(ancestors) != len(expectedNames) {
		t.Fatalf("Expected %d ancestors, got %d", len(expectedNames), len(ancestors))
	}

	for i, expected := range expectedNames {
		if ancestors[i].Name != expected {
			t.Errorf("Ancestor %d: expected %q, got %q", i, expected, ancestors[i].Name)
		}
	}
}
