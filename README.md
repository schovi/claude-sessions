# claude-sessions

A terminal user interface (TUI) for managing Claude sessions across multiple projects. Browse, filter, and clean up your Claude sessions with a beautiful, keyboard-driven interface.

## Overview

`claude-sessions` helps Claude Code power users and multi-project developers manage their Claude sessions efficiently. Instead of manually navigating filesystem directories, you get:

- **Hierarchical folder tree navigation** - Visual tree of all projects with Claude sessions
- **Vim-like keyboard navigation** - Efficient j/k/h/l navigation with expand/collapse controls
- **Smart session filtering** - Identify blank and old sessions automatically
- **Detailed session inspection** - View metadata, timestamps, and conversation counts
- **Settings visibility** - Inspect Claude configuration including MCP servers and tools
- **Safe cleanup operations** - Delete or archive sessions with confirmation

Perfect for developers working across multiple codebases who need a centralized way to understand and maintain their Claude workspace.

## Installation

### Requirements

- Go 1.25.4 or compatible

### Install via go install

```bash
go install github.com/schovi/claude-sessions@latest
```

The binary will be installed to `$GOPATH/bin` (typically `$HOME/go/bin`). Make sure this directory is in your `PATH`.

### Manual Build

```bash
# Clone the repository
git clone https://github.com/schovi/claude-sessions.git
cd claude-sessions

# Build the binary
go build

# Optionally move to a directory in your PATH
mv claude-sessions /usr/local/bin/
```

## Quick Start

### Launch the TUI

```bash
claude-sessions
```

The application will automatically discover all Claude sessions in `~/.claude/projects/` and display them in an interactive tree view.

### Keyboard Navigation

**Tree Navigation (Vim-like keybindings):**
- **j** or **Down**: Move selection down to next node
- **k** or **Up**: Move selection up to previous node
- **h** or **Left**: Collapse current node (or move to parent if already collapsed)
- **l** or **Right**: Expand current node
- **Enter** or **Space**: Toggle expand/collapse on current node
- **g**: Jump to top of tree (first node)
- **G**: Jump to bottom of tree (last visible node)

**General Controls:**
- **Tab**: Switch between folder tree and session list views
- **q** or **Ctrl+C**: Quit the application

### Example Usage Scenarios

**Browse sessions by project:**
1. Launch `claude-sessions`
2. Navigate the folder tree using j/k keys to find your project
3. Press Enter or l to expand folders and view nested projects
4. Press Enter to view all sessions for the selected project
5. Review session metadata (creation date, message count, last modified)

**Navigate deeply nested projects:**
1. Use j/k to move through the tree hierarchy
2. Use l to expand folders and reveal subdirectories
3. Use h to collapse folders or move up to parent directories
4. Use g/G to quickly jump to top or bottom of the tree
5. Session count badges [N] show which folders contain sessions

**Filter out clutter:**
1. Toggle filter options to hide blank sessions (sessions with no messages)
2. Set age threshold to hide sessions older than X days
3. Focus on active and relevant sessions

**Clean up old sessions:**
1. Select sessions you want to remove
2. Press Delete key to initiate cleanup
3. Confirm deletion in the dialog
4. Sessions are safely removed from disk

**Inspect Claude settings:**
1. Select a folder in the tree
2. Press 's' to view settings detail panel
3. See enabled MCP servers, tools, and configuration

## Features

- **Folder Hierarchy Tree View**: Navigate all folders containing Claude sessions with visual tree structure, expand/collapse indicators (▶/▼), and session count badges showing sessions per folder
- **Vim-like Keyboard Navigation**: Efficient j/k/h/l navigation for moving through tree, expanding/collapsing folders, with g/G for quick jumps to top/bottom
- **Per-Folder Session List**: View all valid sessions within selected folder with metadata
- **Session Filtering**: Filter blank sessions (no messages) and old sessions by age
- **Session Cleanup**: Delete sessions with confirmation and safety checks
- **Settings Inspection**: View Claude configuration including MCP servers and enabled tools
- **Concurrent Processing**: Fast session discovery using goroutines for parallel parsing
- **Error Recovery**: Gracefully handles corrupted session files and continues processing

## Development

### Prerequisites

- Go 1.25.4 or higher
- Git

### Setup Development Environment

```bash
# Clone the repository
git clone https://github.com/schovi/claude-sessions.git
cd claude-sessions

# Install dependencies
go mod download

# Build the project
go build
```

### Running Tests

```bash
# Run all tests
go test ./...

# Run tests for specific package
go test ./internal/models
go test ./internal/discovery
go test ./internal/config
go test ./internal/tree

# Run tests with verbose output
go test -v ./...

# Run tests with coverage
go test -cover ./...
```

### Code Formatting

```bash
# Format all Go files
gofmt -w .

# Or use goimports for better import management
goimports -w .
```

### Project Structure

```
claude-sessions/
├── internal/
│   ├── models/       # Data structures (Session, Project, Registry, Settings)
│   ├── discovery/    # Session discovery and JSONL parsing
│   ├── config/       # Settings parsing and defaults
│   └── tree/         # Tree view data structures and rendering
├── agent-os/
│   ├── product/      # Product vision and roadmap
│   ├── specs/        # Feature specifications
│   └── standards/    # Coding standards and conventions
├── go.mod            # Go module definition
└── README.md         # This file
```

## Build Instructions

### Standard Build

```bash
go build -o claude-sessions
```

### Cross-Platform Compilation

**macOS (Intel):**
```bash
GOOS=darwin GOARCH=amd64 go build -o claude-sessions-darwin-amd64
```

**macOS (Apple Silicon):**
```bash
GOOS=darwin GOARCH=arm64 go build -o claude-sessions-darwin-arm64
```

**Linux (64-bit):**
```bash
GOOS=linux GOARCH=amd64 go build -o claude-sessions-linux-amd64
```

**Windows (64-bit):**
```bash
GOOS=windows GOARCH=amd64 go build -o claude-sessions-windows-amd64.exe
```

### Build with Optimizations

```bash
go build -ldflags="-s -w" -o claude-sessions
```

The `-ldflags="-s -w"` flags strip debug information to reduce binary size.

## Technology Stack

- **Framework**: [Bubble Tea](https://github.com/charmbracelet/bubbletea) - The Elm Architecture for Go TUIs
- **UI Components**: [Bubbles](https://github.com/charmbracelet/bubbles) - Common TUI components (viewport for scrolling)
- **Styling**: [Lipgloss](https://github.com/charmbracelet/lipgloss) - Terminal styling library for colors and formatting
- **Language**: Go 1.25.4
- **Testing**: Go's built-in testing package

## License

MIT License

## Links

- **Product Mission**: [agent-os/product/mission.md](agent-os/product/mission.md) - Product vision and user personas
- **Roadmap**: [agent-os/product/roadmap.md](agent-os/product/roadmap.md) - Feature priorities and development phases
- **Tech Stack Details**: [agent-os/product/tech-stack.md](agent-os/product/tech-stack.md) - Detailed technology choices and rationale
- **Specifications**: [agent-os/specs/](agent-os/specs/) - Feature specifications and implementation details
- **Standards**: [agent-os/standards/](agent-os/standards/) - Coding conventions and best practices

## Contributing

We welcome contributions! Please:

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Make your changes following the coding standards in [agent-os/standards/](agent-os/standards/)
4. Add tests for new functionality
5. Ensure all tests pass (`go test ./...`)
6. Format your code (`gofmt -w .`)
7. Commit your changes with clear messages
8. Push to your branch (`git push origin feature/amazing-feature`)
9. Open a Pull Request with a detailed description

## Support

For issues, questions, or feature requests, please open an issue on GitHub.
