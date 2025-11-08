package tree

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func init() {
	// Force lipgloss to render colors in tests by setting color profile
	lipgloss.SetColorProfile(termenv.TrueColor)
}

// Lipgloss styles for tree elements
var (
	// Style for selected node (background color, bold)
	selectedStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("62")).
			Bold(true).
			Foreground(lipgloss.Color("230"))

	// Style for folders with sessions (color, badge format)
	folderWithSessionsStyle = lipgloss.NewStyle().
					Foreground(lipgloss.Color("35"))

	// Style for parent-only folders (muted color)
	parentOnlyStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("245"))

	// Style for tree structure characters
	treeCharsStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("240"))

	// Style for session count badge
	badgeStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("208"))
)

// RenderTreeLines generates the tree structure characters (│, ├, └) for a node
func RenderTreeLines(node *TreeNode, isLastChild bool) string {
	if node.Depth == 0 {
		return ""
	}

	lines := strings.Builder{}

	// Build indentation from parent hierarchy
	ancestors := getAncestors(node)

	// Render indentation for each ancestor level
	for i := 1; i < len(ancestors); i++ {
		ancestor := ancestors[i]
		// Check if this ancestor is the last child of its parent
		isAncestorLast := isLastChildOfParent(ancestor)

		if isAncestorLast {
			lines.WriteString("  ")
		} else {
			lines.WriteString(treeCharsStyle.Render("│ "))
		}
	}

	// Add the connector for this node
	if isLastChild {
		lines.WriteString(treeCharsStyle.Render("└ "))
	} else {
		lines.WriteString(treeCharsStyle.Render("├ "))
	}

	return lines.String()
}

// RenderNode renders a single tree node with expand/collapse indicator and styling
func RenderNode(node *TreeNode, isSelected bool, maxWidth int) string {
	// Determine if this is the last child of its parent
	isLastChild := isLastChildOfParent(node)

	// Build the unstyled line first
	unstyled := strings.Builder{}

	// Add tree structure lines (unstyled for width calculation)
	treeLines := ""
	if node.Depth > 0 {
		ancestors := getAncestors(node)

		// Build indentation
		// Loop through ancestors EXCLUDING the current node (hence len(ancestors)-1)
		for i := 1; i < len(ancestors)-1; i++ {
			ancestor := ancestors[i]
			isAncestorLast := isLastChildOfParent(ancestor)

			if isAncestorLast {
				treeLines += "  "
			} else {
				treeLines += "│ "
			}
		}

		// Add the connector
		if isLastChild {
			treeLines += "└ "
		} else {
			treeLines += "├ "
		}
	}

	unstyled.WriteString(treeLines)

	// Add expand/collapse indicator for non-leaf nodes
	if !node.IsLeaf() {
		if node.IsExpanded {
			unstyled.WriteString("▼ ")
		} else {
			unstyled.WriteString("▶ ")
		}
	} else {
		unstyled.WriteString("  ")
	}

	// Calculate available width for the folder name
	usedWidth := len(unstyled.String())
	availableWidth := maxWidth - usedWidth

	// Add session count badge if present
	badge := ""
	if node.HasSessions() {
		badge = fmt.Sprintf(" [%d]", node.SessionCount)
	}

	// Calculate remaining width for folder name
	nameWidth := availableWidth - len(badge)

	// Truncate folder name if necessary
	displayName := node.Name
	if len(displayName) > nameWidth && nameWidth > 3 {
		displayName = displayName[:nameWidth-3] + "..."
	} else if len(displayName) > nameWidth && nameWidth > 0 {
		displayName = displayName[:nameWidth]
	}

	unstyled.WriteString(displayName)
	unstyled.WriteString(badge)

	// Now apply styling to the complete line
	line := unstyled.String()

	if isSelected {
		// When selected, wrap entire line in selection style
		// Force rendering to stdout to ensure ANSI codes are generated
		renderer := lipgloss.NewRenderer(os.Stdout)
		selectedStyleWithRenderer := renderer.NewStyle().
			Background(lipgloss.Color("62")).
			Bold(true).
			Foreground(lipgloss.Color("230"))
		return selectedStyleWithRenderer.Render(line)
	}

	// When not selected, apply individual styles
	result := strings.Builder{}

	// Re-render with styles
	if node.Depth > 0 {
		ancestors := getAncestors(node)

		// Build indentation with styles
		// Loop through ancestors EXCLUDING the current node (hence len(ancestors)-1)
		for i := 1; i < len(ancestors)-1; i++ {
			ancestor := ancestors[i]
			isAncestorLast := isLastChildOfParent(ancestor)

			if isAncestorLast {
				result.WriteString("  ")
			} else {
				result.WriteString(treeCharsStyle.Render("│ "))
			}
		}

		// Add the connector with style
		if isLastChild {
			result.WriteString(treeCharsStyle.Render("└ "))
		} else {
			result.WriteString(treeCharsStyle.Render("├ "))
		}
	}

	// Add expand/collapse indicator
	if !node.IsLeaf() {
		if node.IsExpanded {
			result.WriteString("▼ ")
		} else {
			result.WriteString("▶ ")
		}
	} else {
		result.WriteString("  ")
	}

	// Apply styling to folder name based on state
	if node.IsLeaf() {
		// Leaf nodes with sessions use folder style
		result.WriteString(folderWithSessionsStyle.Render(displayName))
	} else if node.HasSessions() {
		// Parent nodes with sessions
		result.WriteString(folderWithSessionsStyle.Render(displayName))
	} else {
		// Parent nodes without sessions
		result.WriteString(parentOnlyStyle.Render(displayName))
	}

	// Add styled badge if present
	if badge != "" {
		result.WriteString(badgeStyle.Render(badge))
	}

	return result.String()
}

// RenderTree renders the entire tree with all visible nodes
func RenderTree(root *TreeNode, selectedNode *TreeNode, maxWidth int) string {
	visibleNodes := GetVisibleNodes(root)
	lines := make([]string, 0, len(visibleNodes))

	for _, node := range visibleNodes {
		// Skip rendering the root node if it's empty
		if node.Depth == 0 && node.Name == "" {
			continue
		}

		isSelected := node == selectedNode
		line := RenderNode(node, isSelected, maxWidth)
		lines = append(lines, line)
	}

	return strings.Join(lines, "\n")
}

// getAncestors returns a list of ancestors from root to node (inclusive)
func getAncestors(node *TreeNode) []*TreeNode {
	ancestors := []*TreeNode{}
	current := node

	for current != nil {
		ancestors = append([]*TreeNode{current}, ancestors...)
		current = current.Parent
	}

	return ancestors
}

// isLastChildOfParent returns true if the node is the last child of its parent
func isLastChildOfParent(node *TreeNode) bool {
	if node.Parent == nil {
		return true
	}

	children := node.Parent.Children
	if len(children) == 0 {
		return true
	}

	return children[len(children)-1] == node
}

// stripAnsiCodes removes ANSI escape codes from a string for width calculation
func stripAnsiCodes(s string) string {
	// Simple ANSI code removal - matches ESC[ ... m sequences
	result := strings.Builder{}
	inEscape := false

	for i := 0; i < len(s); i++ {
		if s[i] == '\x1b' && i+1 < len(s) && s[i+1] == '[' {
			inEscape = true
			i++ // skip '['
			continue
		}

		if inEscape {
			if s[i] == 'm' {
				inEscape = false
			}
			continue
		}

		result.WriteByte(s[i])
	}

	return result.String()
}
