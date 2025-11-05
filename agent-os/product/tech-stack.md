# Tech Stack

## Language & Runtime
- **Language:** Go 1.21+
- **Package Manager:** Go modules (go.mod)
- **Build Tool:** Go build / go install

## TUI Framework & Libraries
- **TUI Framework:** Bubble Tea (github.com/charmbracelet/bubbletea) - The Elm Architecture for Go TUIs
- **UI Components:** Bubbles (github.com/charmbracelet/bubbles) - Common TUI components (list, viewport, spinner, etc.)
- **Styling:** Lipgloss (github.com/charmbracelet/lipgloss) - Style definitions and terminal rendering
- **Layout:** Bubble Tea's built-in Model-Update-View pattern

## Data Parsing & Storage
- **JSON Parsing:** encoding/json (Go standard library) - Parse Claude session files
- **File System:** os, path/filepath (Go standard library) - Traverse directories and read files
- **Configuration:** JSON-based config files read via encoding/json

## Key Go Standard Libraries
- **io/fs:** Filesystem interfaces for session discovery
- **sort:** Sorting sessions by timestamps and other criteria
- **time:** Timestamp parsing and age calculations for filtering
- **strings:** String manipulation for search and filtering
- **errors:** Error handling and propagation

## Development & Quality
- **Formatting:** gofmt / goimports - Standard Go formatting
- **Linting:** golangci-lint - Comprehensive Go linting
- **Testing:** Go testing package (testing) - Unit and integration tests
- **Build:** Standard Go toolchain

## Terminal Capabilities
- **ANSI Support:** Lipgloss handles ANSI escape codes for colors and styling
- **Terminal Detection:** Bubble Tea's built-in terminal capability detection
- **Keyboard Input:** Bubble Tea's key event handling
- **Mouse Support:** Optional mouse input via Bubble Tea (if needed)

## File System Assumptions
- **Claude Sessions Location:** ~/.claude/sessions (or configurable path)
- **Claude Settings Location:** Project-specific .claude directories
- **Session Format:** JSON files with standard Claude session structure
- **Configuration:** ~/.config/claude-sessions/config.json (user preferences)

## Distribution
- **Binary Distribution:** Single static Go binary
- **Installation:** go install or direct binary download
- **Platforms:** Cross-platform (macOS, Linux, Windows via Go's cross-compilation)

## Dependencies Philosophy
- **Minimal Dependencies:** Rely on Go standard library where possible
- **Charm Stack:** Use the proven Charm.sh ecosystem (Bubble Tea, Bubbles, Lipgloss) for all TUI needs
- **No External Services:** Pure local application, no API calls or external dependencies
- **Vendoring:** Use go mod vendor for reproducible builds if needed
