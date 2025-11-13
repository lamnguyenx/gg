# Index-Based Repository Listing Implementation Plan

## Overview

Refactor `gg list` and `gg find` to use a pre-built persistent index instead of scanning disk on every invocation. Add `gg index` command to explicitly create/update the index, with optional status checking that can be enabled when needed.

## Current State Analysis

**Current Flow:**
- `gg list` and `gg find` call `loadAllRepos()` which:
  - Loads config from `~/.config/gg/dirs.toml`
  - Calls `scanner.ScanDirectory()` on every registered directory (recursive filesystem scan)
  - Queries git status for every discovered repository
  - Returns in-memory list (discarded after command exits)

**Problem:** Full disk scan on every `list`/`find` invocation is slow and unnecessary.

**Current State:** 
- `gg register` does scan and show results, but doesn't persist them
- No persistent index exists

## Desired End State

1. **`gg index` command** - Explicitly scan directories and persist repository index to disk
2. **Fast `gg list`/`gg find`** - Read from cached index (no disk scanning)
3. **Staleness warning** - Warn user once per session if index is > 1 day old
4. **Optional status checking** - `--status` flag for `gg list` and `gg find` to check git status on-demand

### Verification

- `gg index` creates/updates `~/.config/gg/index.json` with all discovered repos
- `gg list` completes instantly without scanning, reads from index
- `gg find` completes instantly without scanning, reads from index
- `gg list --status` checks git status for each repo (slower, but explicit)
- Warning appears exactly once per shell session if index is stale

## What We're NOT Doing

- Background daemon for continuous indexing
- Automatic re-indexing on file changes
- Git status included in index by default (checked on-demand only)
- Partial indexing (e.g., only re-scan changed directories)
- Compression or advanced formats (simple JSON is fine)

## Implementation Approach

**Phase 1:** Create indexer package to manage persistent repository index
**Phase 2:** Implement `gg index` command for explicit scanning
**Phase 3:** Refactor `gg list` and `gg find` to use index instead of scanning
**Phase 4:** Add optional `--status` flag and staleness warning

---

## Phase 1: Create Indexer Package

### Overview
Create an `indexer` package that handles reading/writing a persistent repository index to disk.

### Changes Required:

#### 1. Define Index Data Structure
**File**: `models/index.go` (new)
**Changes**: Create data structures for persisting repository data

```go
package models

import "time"

// IndexEntry represents a single repository entry in the index
type IndexEntry struct {
	Name       string    `json:"name"`       // e.g., "projects/myapp"
	Path       string    `json:"path"`       // absolute path
	IndexedAt  time.Time `json:"indexedAt"` // when this repo was discovered
}

// Index represents the repository index stored on disk
type Index struct {
	Repositories []IndexEntry `json:"repositories"`
	UpdatedAt    time.Time    `json:"updatedAt"` // when the entire index was last built
}
```

#### 2. Create Indexer Package
**File**: `indexer/indexer.go` (new)
**Changes**: Implement index I/O and indexing logic

```go
package indexer

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/lamnguyenx/gg/models"
	"github.com/lamnguyenx/gg/scanner"
)

const indexFile = "index.json"

// Indexer manages the persistent repository index
type Indexer struct {
	indexPath string
}

// New creates a new indexer
func New() (*Indexer, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	indexPath := filepath.Join(home, ".config/gg", indexFile)
	return &Indexer{indexPath: indexPath}, nil
}

// Load reads the index from disk
func (i *Indexer) Load() (*models.Index, error) {
	data, err := os.ReadFile(i.indexPath)
	if err != nil {
		if os.IsNotExist(err) {
			return &models.Index{
				Repositories: []models.IndexEntry{},
				UpdatedAt:    time.Time{},
			}, nil
		}
		return nil, err
	}

	var idx models.Index
	if err := json.Unmarshal(data, &idx); err != nil {
		return nil, err
	}

	return &idx, nil
}

// Save writes the index to disk
func (i *Indexer) Save(idx *models.Index) error {
	// Ensure directory exists
	dir := filepath.Dir(i.indexPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(idx, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(i.indexPath, data, 0644)
}

// BuildIndex scans all directories and creates a new index
func (i *Indexer) BuildIndex(directories []string) (*models.Index, error) {
	idx := &models.Index{
		Repositories: []models.IndexEntry{},
		UpdatedAt:    time.Now(),
	}

	s := scanner.New()

	for _, dir := range directories {
		repos, err := s.ScanDirectory(dir)
		if err != nil {
			continue
		}

		for _, repo := range repos {
			entry := models.IndexEntry{
				Name:      repo.Name,
				Path:      repo.Path,
				IndexedAt: time.Now(),
			}
			idx.Repositories = append(idx.Repositories, entry)
		}
	}

	return idx, nil
}

// IsStale checks if index is older than 24 hours
func (i *Indexer) IsStale(idx *models.Index) bool {
	if idx.UpdatedAt.IsZero() {
		return true // No index created yet
	}
	return time.Since(idx.UpdatedAt) > 24*time.Hour
}
```

#### 3. Add Index Entry to Repository Model
**File**: `models/models.go`
**Changes**: Add fields to Repository for optional status checking

```go
package models

import "time"

// Directory represents a registered parent directory
type Directory struct {
	Path string `toml:"path"`
}

// Repository represents a discovered git repository
type Repository struct {
	Name       string    // e.g., "projects/myapp"
	Path       string    // absolute path to repo
	Branch     string    // current branch (only if --status checked)
	LastCommit string    // last commit message (only if --status checked)
	Status     string    // "clean", "dirty", "missing" (only if --status checked)
	LastUpdate time.Time // when status was last queried
}

// Config represents the application configuration
type Config struct {
	Directories []Directory `toml:"directories"`
}

// IndexEntry represents a single repository entry in the index
type IndexEntry struct {
	Name      string    `json:"name"`      // e.g., "projects/myapp"
	Path      string    `json:"path"`      // absolute path
	IndexedAt time.Time `json:"indexedAt"` // when this repo was discovered
}

// Index represents the repository index stored on disk
type Index struct {
	Repositories []IndexEntry `json:"repositories"`
	UpdatedAt    time.Time    `json:"updatedAt"` // when the entire index was last built
}
```

### Success Criteria:

#### Automated Verification:
- [ ] New `indexer` package compiles: `go build ./indexer`
- [ ] New `models/index.go` compiles: `go build ./models`
- [ ] Unit tests for indexer pass: `go test ./indexer`
- [ ] Indexer can save and load index file: `go test ./indexer -v`
- [ ] Index file is valid JSON when saved
- [ ] Staleness detection works correctly for various timestamps

#### Manual Verification:
- [ ] Index file is created at `~/.config/gg/index.json`
- [ ] Index file is human-readable JSON
- [ ] Index file contains all discovered repositories
- [ ] Index file has correct timestamps

---

## Phase 2: Implement `gg index` Command

### Overview
Add `gg index` command to explicitly scan directories and build the repository index.

### Changes Required:

#### 1. Add `gg index` Command Handler
**File**: `cmd/gg/main.go`
**Changes**: Add case for `index` command and implement handler

```go
// In switch statement, add:
case "index":
	handleIndex()

// Add new function:
func handleIndex() {
	cfgMgr, err := config.New()
	if err != nil {
		log.Fatalf("failed to create config manager: %v", err)
	}

	cfg, err := cfgMgr.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	if len(cfg.Directories) == 0 {
		fmt.Println("no directories registered")
		return
	}

	// Get directory paths
	var dirs []string
	for _, d := range cfg.Directories {
		dirs = append(dirs, d.Path)
	}

	// Build index
	indexer, err := indexer.New()
	if err != nil {
		log.Fatalf("failed to create indexer: %v", err)
	}

	idx, err := indexer.BuildIndex(dirs)
	if err != nil {
		log.Fatalf("failed to build index: %v", err)
	}

	// Save index
	if err := indexer.Save(idx); err != nil {
		log.Fatalf("failed to save index: %v", err)
	}

	fmt.Printf("indexed %d repositories\n", len(idx.Repositories))
}
```

#### 2. Update Help Text
**File**: `cmd/gg/main.go`
**Changes**: Add `index` command to help text

```go
// In main() function help output:
fmt.Println("  index             - rebuild repository index")

// In printHelp() function:
fmt.Println("  index             - rebuild repository index from registered directories")
```

### Success Criteria:

#### Automated Verification:
- [ ] Code compiles: `go build ./cmd/gg`
- [ ] `gg index` command is recognized (no "unknown command" error)
- [ ] Index file is created at `~/.config/gg/index.json` after running `gg index`
- [ ] Index file contains the correct number of repositories
- [ ] Index JSON is valid: `cat ~/.config/gg/index.json | jq .`

#### Manual Verification:
- [ ] Run `gg register /path/to/repos` then `gg index`
- [ ] Verify `~/.config/gg/index.json` contains expected repositories
- [ ] Verify output shows correct repository count
- [ ] Run `gg index` again, confirm it updates the `updatedAt` timestamp

---

## Phase 3: Refactor `gg list` and `gg find` to Use Index

### Overview
Modify `handleList()` and `handleFind()` to read from index instead of scanning disk.

### Changes Required:

#### 1. Create Helper to Convert Index to Repositories
**File**: `indexer/indexer.go`
**Changes**: Add method to convert IndexEntry to Repository (optionally with status)

```go
// In indexer package, add:

// ToRepositories converts index entries to Repository objects
// If checkStatus is true, also queries git status for each repo
func ToRepositories(entries []models.IndexEntry, checkStatus bool) []models.Repository {
	var repos []models.Repository

	for _, entry := range entries {
		repo := models.Repository{
			Name: entry.Name,
			Path: entry.Path,
		}

		if checkStatus {
			status := git.GetStatus(repo.Path)
			repo.Branch = status.Branch
			repo.LastCommit = status.LastCommit
			repo.Status = status.Status
			repo.LastUpdate = time.Now()
		}

		repos = append(repos, repo)
	}

	return repos
}
```

#### 2. Add Staleness Warning
**File**: `indexer/indexer.go`
**Changes**: Add package-level variable to track if warning was shown

```go
package indexer

var stalenessWarningShown = false

// CheckAndWarnStale prints a warning if index is stale
// Returns true if warning was shown
func CheckAndWarnStale(idx *models.Index) bool {
	if stalenessWarningShown {
		return false
	}

	if idx.UpdatedAt.IsZero() {
		fmt.Fprintln(os.Stderr, "warning: repository index not yet created. Run 'gg index' first.")
		stalenessWarningShown = true
		return true
	}

	if time.Since(idx.UpdatedAt) > 24*time.Hour {
		fmt.Fprintf(os.Stderr, "warning: repository index is %v old. Run 'gg index' to refresh.\n",
			time.Since(idx.UpdatedAt).Round(time.Hour))
		stalenessWarningShown = true
		return true
	}

	return false
}
```

#### 3. Refactor `handleList()`
**File**: `cmd/gg/main.go`
**Changes**: Refactor to read from index with optional status checking

```go
func handleList() {
	// Parse flags
	fs := flag.NewFlagSet("list", flag.ExitOnError)
	checkStatus := fs.Bool("status", false, "check git status for each repo")
	fs.Parse(os.Args[2:])

	// Load index
	indexer, err := indexer.New()
	if err != nil {
		log.Fatalf("failed to create indexer: %v", err)
	}

	idx, err := indexer.Load()
	if err != nil {
		log.Fatalf("failed to load index: %v", err)
	}

	if len(idx.Repositories) == 0 {
		fmt.Println("no repositories found. Run 'gg index' first.")
		return
	}

	// Check staleness
	indexer.CheckAndWarnStale(idx)

	// Convert to Repository objects with optional status checking
	repos := indexer.ToRepositories(idx.Repositories, *checkStatus)

	// Display
	for _, repo := range repos {
		status := repo.Status
		if status == "" {
			status = "unknown"
		}
		branch := repo.Branch
		if branch == "" {
			branch = "?"
		}
		fmt.Printf("%s [%s] (%s)\n", repo.Name, status, branch)
	}
}
```

#### 4. Refactor `handleFind()`
**File**: `cmd/gg/main.go`
**Changes**: Refactor to read from index with optional status checking

```go
func handleFind(query string) {
	// Parse flags for --status
	// Note: This is tricky because find already uses positional arg for query
	// For now, implement without --status flag
	// Could be enhanced later with: gg find --status [query]

	// Load index
	indexer, err := indexer.New()
	if err != nil {
		log.Fatalf("failed to create indexer: %v", err)
	}

	idx, err := indexer.Load()
	if err != nil {
		log.Fatalf("failed to load index: %v", err)
	}

	if len(idx.Repositories) == 0 {
		fmt.Println("no repositories found. Run 'gg index' first.")
		return
	}

	// Check staleness
	indexer.CheckAndWarnStale(idx)

	// Convert to Repository objects (status check not needed for finder UI)
	repos := indexer.ToRepositories(idx.Repositories, false)

	// Create and run finder UI
	finder := tui.NewFinder(repos)
	selected, err := finder.Run()
	if err != nil {
		log.Fatalf("finder error: %v", err)
	}

	// Output selected repo path to stdout
	if selected != nil {
		fmt.Println(selected.Path)
	}
}
```

#### 5. Remove `loadAllRepos()` Function
**File**: `cmd/gg/main.go`
**Changes**: Delete the `loadAllRepos()` function (no longer needed)

```go
// DELETE THIS FUNCTION - no longer used
// func loadAllRepos() []models.Repository { ... }
```

#### 6. Update Help Messages
**File**: `cmd/gg/main.go`
**Changes**: Update help to mention `gg index` requirement

```go
// In help output:
fmt.Println("  list              - list indexed repositories (run 'gg index' first)")
fmt.Println("  list --status     - list repositories with git status checking")
fmt.Println("  find [query]      - open finder UI for indexed repositories")
```

### Success Criteria:

#### Automated Verification:
- [ ] Code compiles: `go build ./cmd/gg`
- [ ] `gg list` reads from index file (not scanning disk): verify no filesystem scan occurs
- [ ] `gg list` completes instantly on large index (< 100ms for 1000 repos)
- [ ] `gg list --status` checks git status: slower but works
- [ ] `gg find` reads from index (not scanning disk)
- [ ] Staleness warning appears exactly once per session if index is > 1 day old
- [ ] `loadAllRepos()` function is removed and code still compiles

#### Manual Verification:
- [ ] Run `gg index` to create/update index
- [ ] Run `gg list` - shows results from index instantly (no delay)
- [ ] Run `gg list --status` - checks git status, shows status/branch for each repo
- [ ] Run `gg find` - opens finder UI instantly
- [ ] Delete index file, run `gg list` - shows helpful message suggesting `gg index`
- [ ] Run `gg index` on dated index (manually set timestamp), then run `gg list` - warning appears once
- [ ] Run `gg list` again in same shell - warning does NOT appear again (showing it was only once)

---

## Phase 4: Update Documentation and Testing

### Overview
Update README and help text to reflect the new index-based approach.

### Changes Required:

#### 1. Update README.md
**File**: `README.md`
**Changes**: Document new workflow

```markdown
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

To also check current git status for each repo:

```bash
gg list --status
```

Note: Checking status is slower since it queries each repo's `.git` directory.

### Find and Navigate

```bash
gg find [query]
```

Opens an interactive fuzzy finder using the cached index. If the index is older than 1 day, a warning is shown.

### Update Performance

For large numbers of repositories:

- `gg index` may take a few seconds (depends on number of repos and disk speed)
- `gg list` and `gg find` are instant (reading from cache)
- `gg list --status` takes time proportional to number of repos shown
```

#### 2. Update Command Help
**File**: `cmd/gg/main.go`
**Changes**: Already done in Phase 3

### Success Criteria:

#### Automated Verification:
- [ ] README.md renders without syntax errors
- [ ] All command examples are accurate and work when executed

#### Manual Verification:
- [ ] README is clear about the two-step workflow: `gg register` → `gg index` → `gg list`/`gg find`
- [ ] User understands why `gg list` is instant now
- [ ] User understands when to use `gg list --status`

---

## Testing Strategy

### Unit Tests:
- Indexer Save/Load operations work correctly
- Index staleness detection works for various timestamps
- ToRepositories conversion creates correct Repository objects
- Flag parsing for `--status` works correctly

### Integration Tests:
- Full workflow: `gg register` → `gg index` → `gg list` → `gg find`
- Index is created at correct path
- Stale index warning appears once per session
- `gg list --status` correctly adds git status to results

### Manual Testing Steps:
1. Create test directory structure with git repos
2. Run `gg register /test/path`
3. Run `gg index` - verify index file created
4. Run `gg list` - verify instant results from cache
5. Run `gg list --status` - verify git status checked
6. Run `gg find` - verify finder opens with cached data
7. Manually set index `UpdatedAt` to > 24h old
8. Run `gg list` in new shell - verify warning appears
9. Run `gg list` again in same shell - verify warning does NOT appear
10. Delete index, run `gg list` - verify helpful error message

## Performance Considerations

**Before:** `gg list` scans entire filesystem, queries git status = slow (seconds for many repos)
**After:** `gg list` reads JSON file = fast (milliseconds)

Trade-off: Requires explicit `gg index` after registering directories, but much faster for repeated `list`/`find` operations.

## Migration Notes

- Existing users need to run `gg index` once after updating
- No data loss (index can be regenerated anytime)
- Old `dirs.toml` config still works, just add new index workflow
- No backwards compatibility issues (index is new)

## References

- Scanner logic: `scanner/scanner.go`
- Git status queries: `git/status.go`
- Config loading: `config/manager.go`
