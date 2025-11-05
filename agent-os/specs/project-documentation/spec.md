# Specification: Project Documentation

## Goal
Create comprehensive documentation for both human developers and AI agents to understand, use, and contribute to the claude-sessions TUI application.

## User Stories
- As a developer, I want clear README documentation so that I can quickly understand the project, install it, and start using it effectively
- As Claude Code agent, I want CLAUDE.md codebase context so that I can understand the architecture, data structures, and conventions when making code changes

## Specific Requirements

**README.md for human developers**
- Project overview describing claude-sessions as a TUI for managing Claude sessions across multiple projects
- Installation instructions including Go version requirements and build commands
- Quick start guide with example usage scenarios
- Features list highlighting folder tree navigation, session filtering, and cleanup capabilities
- Development setup instructions for contributors including running tests
- Build instructions for creating binaries and cross-platform compilation
- License information (MIT or similar open source license)
- Link to product mission and roadmap documents for deeper context

**CLAUDE.md for AI agent consumption**
- Project architecture overview describing Bubble Tea TUI pattern with Model-Update-View
- Package structure documentation for internal/models, internal/discovery, and internal/config
- Key data structures with their purposes: Session, Project, Settings, Registry
- Code organization principles following Go standard layout
- Discovery and parsing patterns for JSONL session files
- Concurrency patterns used for session parsing with goroutines and channels
- Error handling conventions distinguishing recoverable vs fatal errors
- Testing approach using Go's testing package with unit and integration tests

**Documentation maintenance guidelines**
- Update README when adding major features or changing installation process
- Update CLAUDE.md when adding new packages, data structures, or architectural patterns
- Keep examples in README synchronized with actual CLI behavior
- Document breaking changes clearly in both files
- Review documentation in pull requests alongside code changes

**Documentation style and formatting**
- Use clear, concise Markdown with proper heading hierarchy
- Include code examples using fenced code blocks with language hints
- Use bullet points for lists and features rather than long paragraphs
- Include ASCII diagrams for architecture visualization where helpful
- Keep tone professional but friendly for README, technical and precise for CLAUDE.md

**Cross-referencing and navigation**
- Link from README to product mission, roadmap, and standards documents in agent-os/
- Reference implemented features with links to their spec documents
- Include file path examples using actual project structure
- Link to relevant Go package documentation where applicable

## Visual Design
No visual assets for this documentation feature.

## Existing Code to Leverage

**Package structure from internal/ directory**
- Reference internal/models package containing Session, Project, Settings, and Registry structs
- Reference internal/discovery package implementing JSONL parsing and concurrent session loading
- Reference internal/config package for settings.json parsing
- Document the separation between data models, business logic, and configuration

**Product documentation in agent-os/product/**
- Reference mission.md for product vision and user personas
- Reference tech-stack.md for detailed technology choices and rationale
- Reference roadmap.md for feature prioritization and development phases
- Link these documents from README for contributor context

**Spec pattern from session-discovery-parsing**
- Follow spec.md structure showing Goal, User Stories, Requirements, and Out of Scope sections
- Reference session-discovery-parsing as foundational feature that documentation should explain
- Use similar technical depth and clarity in describing architecture

**Go module definition from go.mod**
- Document module path github.com/schovi/claude-sessions
- List key dependencies: Bubble Tea, Bubbles, Lipgloss from Charm.sh ecosystem
- Include Go version requirement (1.25.4 or compatible)

**Concurrent processing patterns from orchestrator.go**
- Document goroutine usage with sync.WaitGroup for parallel session parsing
- Explain buffered channel semaphore pattern for limiting concurrent file reads
- Describe mutex-protected shared data structures during concurrent operations
- Reference these patterns as established conventions for new concurrent code

## Out of Scope
- API documentation generation tools like godoc hosting (rely on standard go doc command)
- Detailed inline code documentation beyond what exists in source comments
- User manual or tutorial beyond README quick start
- Changelog generation automation (manual CHANGELOG.md maintenance acceptable)
- Documentation website or hosted docs (Markdown files in repo sufficient)
- Contribution workflow automation (simple CONTRIBUTING.md section in README sufficient)
- Examples directory with sample code (README examples sufficient for MVP)
- Video tutorials or screencasts
- Internationalization of documentation (English only)
- Documentation testing beyond manual review and link validation
