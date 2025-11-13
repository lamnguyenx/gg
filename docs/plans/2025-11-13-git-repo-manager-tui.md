# Git Repo Manager (gg) Implementation Plan

## Overview

Build a Go CLI tool that works like fzf for git repositories. Users register parent directories via `gg register [DIR]`. The tool builds a searchable index, and when invoked via shell keybinding (Ctrl+G by default), displays an fzf-like fuzzy finder interface. Users can search for repos, press Enter to cd into the selected repo. The app handles all repo discovery and indexing, while shell integration handles the directory change.

## Current State Analysis

Starting from scratch. No existing codebase.

## Desired End State

A functioning Git Repo Manager (gg) that:
- Stores parent directories in `~/.config/gg/dirs.toml` (TOML format)
- Indexes all discovered repos on startup and after `gg register`
- CLI commands: `gg register [DIR]`, `gg unregister [DIR]`, `gg list`, `gg find [QUERY]`
- `gg find` opens fzf-like fuzzy finder interface (can be triggered with Ctrl+G via shell keybinding)
- Fuzzy search filters repos by name as user types
- Shows discovered repos with format `parent/repo` (e.g., `projects/myapp`)
- Displays repo status (clean/dirty) and current branch in preview pane
- Resolves symlinks to absolute paths, prevents symlink loops
- Detects nested repos (e.g., both `/projects/foo` and `/projects/foo/bar` if both have `.git`)
- Outputs selected repo path to stdout (for shell integration to handle `cd`)
- Handles missing repos gracefully (skips on scan, user can unregister)

**Verification**: User runs `gg register ~/projects`, then presses Ctrl+G in shell, types partial repo name, sees filtered results with preview info, hits Enter, and shell changes to that directory.

## What We're NOT Doing

- Pull/push/fetch/merge operations (status queries only)
- Interactive TUI for directory registration (CLI-only)
- Unit tests
- Windows optimization
- Team/workspace features
- Custom fuzzy matching algorithm (use existing library or simple substring matching)

## Implementation Approach

**Modular architecture**:
- `config/`: Load/save parent directories from TOML
- `scanner/`: Recursively find git repos with symlink handling
- `git/`: Query repo status (branch, clean/dirty)
- `finder/`: Fuzzy search and filtering on indexed repos
- `tui/`: tview-based finder UI (similar to fzf)
- `cmd/`: CLI command handlers (register, unregister, list, find)
- `models/`: Directory and Repository structs

**Key design decisions**:
1. Index repos on startup and after `gg register` (not queried at runtime) → fast searches
2. Symlink resolution via `filepath.EvalSymlinks` + visited path tracking → prevents loops
3. Git status only (no mutations) → safe, read-only operations
4. `gg find` outputs selected repo path to stdout → shell integration via keybinding
5. Minimal TUI dependency → use tview for finder interface (similar to fzf)

---

## Phase 1: Project Setup & Architecture

**Goal**: Initialize Go project, define data structures, create directory layout.

**Deliverables**:
- `go.mod` with dependencies: `tview`, `go-toml/v2`
- Core structs: `Directory`, `Repository`, `Config`
- Directory structure: `config/`, `scanner/`, `git/`, `tui/`, `models/`
- `main.go` entry point

**Success Criteria**:
- Binary builds: `go build -o gg ./`
- No import errors

---

## Phase 2: Directory Registry & Scanner System

**Goal**: Implement TOML config persistence and recursive directory scanning with symlink safety.

**Key challenge**: Prevent infinite loops from circular symlinks while resolving to absolute paths.

**Implementation**:
- `config.Manager`: Load/save `dirs.toml` at `~/.config/gg/`
- `scanner.Scanner`: Recursive scan with `filepath.EvalSymlinks`
  - Track visited real paths (after symlink resolution) in map to detect loops
  - Skip `.git` when iterating (already checked if dir is a repo)
  - Skip hidden directories (except as needed)
  - Stop at first `.git` directory found (don't recurse further)
- Commands: `:register <path>` adds directory (validates exists), `:remove <path>` removes

**Success Criteria**:
- Config file created/persisted at `~/.config/gg/dirs.toml`
- `:register /path/to/projects` adds directory and rescans
- Circular symlinks don't cause infinite loops
- Repos resolve to absolute paths in output

---

## Phase 3: Finder TUI & Search Interface

**Goal**: Build fzf-like TUI interface for searching and selecting repos.

**Layout** (inspired by fzf):
- Top: Search input field with prompt `> ` and user query
- Middle: Filtered repo list (showing `parent/repo [status]`)
- Bottom: Info line (e.g., `5/42` showing filtered/total)
- Right side (optional): Preview pane showing selected repo's branch, status

**Key flow**:
- `gg find` loads indexed repos
- User types query → live filtering of repos by name
- Arrow keys navigate filtered list
- Enter selects repo → outputs path to stdout and exits
- ESC cancels and exits without output

**Success Criteria**:
- Finder UI displays and accepts input
- Live filtering works as user types
- Navigation (arrow keys) works
- Enter outputs selected repo path
- ESC exits without output

---

## Phase 4: CLI Commands

**Goal**: Implement CLI commands for directory management and repo listing.

**Commands**:
- `gg register <path>` - add directory to config and index repos
- `gg unregister <path>` - remove directory from config  
- `gg list` - list all indexed repos with status
- `gg find [QUERY]` - open finder UI (optional initial query filter)
- `gg help` - show command reference

**Implementation notes**:
- Each command should be modular and testable
- `gg register` should scan and rebuild index after adding directory
- `gg unregister` should remove directory and rebuild index
- `gg list` outputs all repos in a simple format (for shell scripting)
- `gg find` is the main interactive mode

**Success Criteria**:
- Commands parse correctly (including paths with spaces)
- `gg register` adds directory and reindexes
- `gg unregister` removes directory and reindexes
- `gg list` outputs repo list in usable format
- Error handling for non-existent paths
- Help text clear and complete

---

## Phase 5: Git Status Integration

**Goal**: Query git status for each discovered repo to populate branch, commits, and clean/dirty state.

**Implementation**:
- `git.GetStatus(repoPath)`: Query only (no mutations)
  - Check path exists → set status to "missing" if not
  - `git rev-parse --abbrev-ref HEAD` → get branch
  - `git log -1 --pretty=%B` → get last commit (truncate to 50 chars)
  - `git status --porcelain` → determine clean vs dirty
  - Return populated `Repository` struct with LastUpdate timestamp

**Integration**:
- `performScan()` calls scanner, then calls `git.GetStatus()` for each discovered repo
- Results cached in memory, refreshed on `:update`

**Success Criteria**:
- Clean repos show "clean" status
- Dirty repos show "dirty" status
- Branch and commit message display correctly
- Missing paths show "missing" status

---

## Phase 5: Shell Integration & Testing

**Goal**: Add shell keybinding support, documentation, and comprehensive manual testing.

**Shell integration** (bash/zsh example):
```bash
# Add to .bashrc / .zshrc
bind '"\C-g": "$(gg find)\n"'  # Bash
bindkey '^g' 'gg find'         # Zsh  
```

**Keybindings in finder** (tview-based):
- Arrow Up/Down - navigate filtered list
- Page Up/Down - scroll faster
- Enter - select repo and output path
- ESC/Ctrl+C - cancel without output
- Ctrl+U - clear search input

**Documentation**:
- README with usage, commands, keybindings, config format
- Shell integration instructions for bash/zsh/fish
- Example of setting up Ctrl+G keybinding

**Testing** (manual):
1. Initial setup: Register first directory, verify index created
2. Directory registration: Register multi-level directory, verify nested repos discovered
3. Nested repos: Verify both parent and nested repos appear (e.g., `/projects/foo` and `/projects/foo/bar`)
4. Symlinks: Register via symlink, verify repos resolve to absolute paths, test circular symlink (no loop)
5. Status detection: Create dirty/clean repos, verify detection in `gg list` and finder preview
6. Fuzzy search: Type partial name, verify filtering works
7. Finder UI: Navigate with arrows, press Enter to select, verify stdout output
8. Command parsing: Test paths with spaces, invalid commands
9. Multiple directories: Register 2+ dirs, verify repos from both appear
10. Unregister: Remove directory, verify repos disappear on next run
11. Edge cases: Non-existent dir (error), empty dir (nothing discovered), git repo as directory (discovers itself)

**Success Criteria**:
- Binary builds without errors
- No panics during normal operations
- All finder keybindings work
- Fuzzy search filters correctly
- Enter outputs path to stdout
- Nested repos discovered correctly
- Symlinks handled safely
- Shell keybinding integration works with Ctrl+G

---

## Testing Strategy

**Manual scenarios** (see Phase 5 for details):
- Directory registration and indexing
- Symlink resolution and loop prevention
- Status detection for clean/dirty repos
- Fuzzy search and filtering
- Finder UI navigation and output
- Shell integration (Ctrl+G keybinding)

**Performance notes**:
- Scanning is synchronous; for 1000+ repos, display a spinner
- Index is cached in memory, rebuilt only on `gg register`/`gg unregister`
- Git status queries can block UI; consider threading for large repos if needed

## Migration Notes

N/A - New project.

## References

- tview: https://github.com/rivo/tview
- filepath.EvalSymlinks: https://pkg.go.dev/path/filepath
- TOML: https://toml.io
