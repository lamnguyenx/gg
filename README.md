# gg - Git Repo Manager

A command-line tool that works like fzf for navigating git repositories. Quickly jump to any registered git repo with Ctrl+G.

## Installation

```bash
make build
sudo cp gg /usr/local/bin/
```

## Usage

### Register a directory

```bash
gg register ~/projects
gg register ~/work
```

This scans the directory recursively for git repositories and stores it in `~/.config/gg/dirs.toml`.

### Create/Update Repository Index

The repository list is built from a persistent index file. Create or update it explicitly:

```bash
gg index
```

This scans all registered directories and updates `~/.config/gg/index.json`.

### List Repositories (Cached)

```bash
gg list
```

Lists all repositories from the cached index (instant, no scanning).

Output:
```
projects/myapp [unknown] (?)
projects/utils [unknown] (?)
work/api [unknown] (?)
...
```

To also check current git status for each repo:

```bash
gg list --status
```

Note: Checking status is slower since it queries each repo's `.git` directory. Output with status:
```
projects/myapp [clean] (main)
projects/utils [dirty] (dev)
work/api [clean] (master)
...
```

### Find and Navigate

```bash
gg find [query]
```

Opens an interactive fuzzy finder using the cached index. Type to search, use arrow keys or Ctrl+J/Ctrl+K to navigate, press Enter to select.

Outputs the selected repo path to stdout.

### Shell Integration

Add to your `~/.bashrc` or `~/.zshrc`:

**Bash:**
```bash
bind '"\C-g": "cd $(gg find)\n"'
```

**Zsh:**
```bash
function _gg_cd() {
  local dir=$(gg find)
  [ -n "$dir" ] && cd "$dir"
}
bindkey '^g' '_gg_cd'
```

Now press Ctrl+G in your shell to open the finder and jump to a repo.

### Commands

- `gg register <path>` - Register a directory for scanning
- `gg unregister <path>` - Unregister a directory
- `gg index` - Rebuild repository index from registered directories
- `gg list [--status]` - List indexed repositories (use --status to check git status)
- `gg find [query]` - Open interactive finder to search indexed repos (optional initial query)
- `gg dirs` - List all registered directories
- `gg help` - Show help message

## Finder Keybindings

- Arrow Up/Down - Navigate list
- Page Up/Down - Scroll faster
- Enter - Select repo and output path
- ESC / Ctrl+C - Cancel without selection
- Ctrl+U - Clear search input
- Ctrl+J / Ctrl+K - Alternative navigation (Vim-like)

## Configuration

Config is stored at `~/.config/gg/dirs.toml`:

```toml
[[directories]]
path = "/home/user/projects"

[[directories]]
path = "/home/user/work"
```

## Status Indicators

- `clean` - No uncommitted changes
- `dirty` - Has uncommitted changes
- `missing` - Directory no longer exists
- Branch name shown in parentheses

## Architecture

```
models/      - Core data structures (Directory, Repository, Config)
config/      - TOML config loading/saving
scanner/     - Recursive git repo discovery with symlink handling
git/         - Git status queries
finder/      - Fuzzy search and filtering
tui/         - tview-based interactive UI
cmd/gg/      - CLI entry point
```

## Implementation Status

- [x] Phase 1: Project setup & core structures
- [x] Phase 2: Config persistence & directory scanning
- [x] Phase 3: Finder UI & search interface
- [x] Phase 4: CLI commands
- [x] Phase 5: Git status integration
- [ ] Phase 6: Shell integration testing & polish

## Performance

- `gg register` - Instant (just adds to config)
- `gg index` - Depends on disk and repo count (must scan all directories)
- `gg list` - Fast (reads from cached index)
- `gg list --status` - Slow (queries git status for each repo)
- `gg find` - Fast (reads from cached index)

For 1000+ repos, `gg index` may take several seconds. `gg list` and `gg find` are instant after indexing.

## Known Limitations

- Symlinks are resolved to absolute paths (prevents loops)
- No support for submodules
- Nested repos (both parent and child) both appear in results
- Read-only operations only (no pull/push/fetch)
- Index must be manually refreshed with `gg index` after directory changes

## Future Enhancements

- Async scanning with progress spinner for large directories
- Custom sorting (by name, last modified, status)
- Filtering by status (show only dirty repos)
- Preview pane with last commit details
- Integration with tmux/screen
- Background daemon to keep index updated
- Watching directories for changes
