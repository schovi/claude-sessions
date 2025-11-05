# Product Mission

## Pitch
claude-sessions is a terminal user interface (TUI) application that helps Claude Code power users and multi-project developers manage their Claude sessions and settings by providing a beautiful, centralized workspace for browsing, filtering, and cleaning up sessions across all their projects.

## Users

### Primary Customers
- **Multi-project developers**: Developers working across multiple codebases who need to manage Claude sessions in different project contexts
- **Claude Code power users**: Heavy users of Claude Code who accumulate many sessions and need efficient ways to navigate and maintain them

### User Personas

**Sarah, the Freelance Developer** (28-45)
- **Role:** Full-stack developer managing 5-15 active client projects
- **Context:** Switches between different projects daily, uses Claude Code extensively for each project
- **Pain Points:**
  - Loses track of which sessions belong to which projects
  - Difficulty finding recent or important sessions across projects
  - Sessions folder becomes cluttered with old/experimental sessions
  - No visibility into what Claude settings are configured per project
- **Goals:**
  - Quickly navigate to the right session for the right project
  - Clean up old sessions without manually searching filesystem
  - Understand Claude configuration differences between projects

**Mike, the Engineering Lead** (30-50)
- **Role:** Tech lead managing a microservices architecture with 10+ repositories
- **Context:** Uses Claude Code to maintain consistency across services, reviews team's Claude usage
- **Pain Points:**
  - Cannot easily see which repositories have Claude sessions active
  - Difficult to audit MCP tools and settings across different services
  - Needs to clean up sessions periodically but manual process is tedious
  - Hard to identify which sessions are stale vs. active
- **Goals:**
  - Get a bird's eye view of all Claude activity across repositories
  - Standardize Claude settings across similar projects
  - Efficiently archive or remove unused sessions

## The Problem

### Session Management Chaos
Claude Code users accumulate sessions across multiple projects over time, but have no centralized way to view, navigate, or manage these sessions. The filesystem-based storage makes it difficult to answer basic questions like "Which projects have active sessions?", "What are my most recent sessions?", or "Which sessions can I safely delete?". This leads to cluttered session directories, difficulty finding the right session, and no visibility into per-project Claude settings like MCP tools and enabled features.

**Our Solution:** A polished TUI that provides hierarchical navigation, intelligent filtering, and detailed session/settings inspection - all in one beautiful, keyboard-driven interface that feels native to the terminal workflow.

## Differentiators

### Beautiful Terminal Experience
Unlike command-line scripts or file system browsers, we provide a purpose-built TUI using Bubble Tea that makes session management feel smooth, intuitive, and visually appealing. This results in a tool that developers actually enjoy using rather than avoiding until cleanup becomes urgent.

### Session Intelligence
Rather than just listing files, we parse and understand Claude session data to provide smart filtering (blank sessions, old sessions), sorting by actual usage, and detailed settings inspection. This results in actionable insights instead of raw data dumps.

### Hierarchical Project Context
Unlike flat session lists, we organize sessions by project folder hierarchy, making it natural to understand which sessions belong to which projects. This results in faster navigation and better mental models of your Claude workspace.

## Key Features

### Core Features
- **Folder Hierarchy Tree:** Navigate a visual tree of all folders where Claude has sessions or settings, providing spatial awareness of your Claude workspace
- **Per-Folder Session List:** View all valid sessions within a selected folder, with clear identification of each session's purpose and status
- **Global Session View:** See all sessions across all folders sorted by last usage time, making it easy to find recent work regardless of project
- **Session Filtering:** Intelligently filter out blank or old sessions to focus on what matters, with clear criteria for what gets filtered
- **Settings Detail View:** Inspect Claude settings for each folder including enabled tools, MCP configurations, and other project-specific settings
- **Session Cleanup:** Safely delete or archive sessions with confirmation, keeping your workspace tidy without manual filesystem operations

### Advanced Features
- **Search and Filter:** Quickly find sessions by project name, date range, or content type
- **Bulk Operations:** Select multiple sessions for batch cleanup or archival
- **Settings Comparison:** Compare Claude settings between different projects to identify discrepancies
- **Export Session Data:** Export session metadata for backup or analysis purposes
