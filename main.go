package main

import (
	"fmt"
	"log"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/schovi/claude-sessions/internal/discovery"
	"github.com/schovi/claude-sessions/internal/tree"
)

// mainModel wraps TreeModel to satisfy tea.Model interface
type mainModel struct {
	treeModel tree.TreeModel
}

func (m mainModel) Init() tea.Cmd {
	return m.treeModel.Init()
}

func (m mainModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Handle quit key
	if msg, ok := msg.(tea.KeyMsg); ok {
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}

	// Delegate to tree model
	updatedTree, cmd := m.treeModel.Update(msg)
	m.treeModel = updatedTree
	return m, cmd
}

func (m mainModel) View() string {
	return m.treeModel.View() + "\n\nPress 'q' to quit | j/k: navigate | h/l: collapse/expand | g/G: top/bottom | Enter/Space: toggle"
}

func main() {
	// Discover all Claude sessions
	registry, settings, stats, err := discovery.DiscoverAllSessions()
	if err != nil {
		log.Fatalf("Failed to discover sessions: %v", err)
	}

	// Log stats (settings is available but not used yet)
	_ = settings
	log.Printf("Discovery stats: %+v", stats)

	// Get projects from registry
	projects := registry.GetAllProjects()

	if len(projects) == 0 {
		fmt.Println("No projects found in ~/.claude/projects/")
		os.Exit(0)
	}

	// Build tree from projects
	root := tree.BuildTree(projects)

	// Get terminal size (will be updated by WindowSizeMsg)
	width, height := 80, 24 // Default fallback

	// Create tree model
	treeModel := tree.NewTreeModel(root, width, height)

	// Wrap in main model
	model := mainModel{treeModel: treeModel}

	// Start Bubble Tea program
	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		log.Fatalf("Error running program: %v", err)
	}
}
