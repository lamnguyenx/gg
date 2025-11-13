package scanner

import (
	"os"
	"path/filepath"

	"github.com/lamnguyenx/gg/models"
)

// Scanner recursively finds git repositories
type Scanner struct {
	visited map[string]bool // track visited real paths to prevent loops
}

// New creates a new scanner
func New() *Scanner {
	return &Scanner{
		visited: make(map[string]bool),
	}
}

// ScanDirectory recursively scans a directory for git repos
func (s *Scanner) ScanDirectory(rootPath string) ([]models.Repository, error) {
	s.visited = make(map[string]bool) // reset visited for each scan
	var repos []models.Repository

	// Resolve to absolute path
	absPath, err := filepath.Abs(rootPath)
	if err != nil {
		return nil, err
	}

	// Resolve symlinks
	realPath, err := filepath.EvalSymlinks(absPath)
	if err != nil {
		return nil, err
	}

	// Check if path exists
	if _, err := os.Stat(realPath); err != nil {
		return nil, err
	}

	s.scan(realPath, rootPath, &repos)
	return repos, nil
}

// scan is the recursive scanning function
func (s *Scanner) scan(realPath, relativePath string, repos *[]models.Repository) {
	// Prevent infinite loops from circular symlinks
	if s.visited[realPath] {
		return
	}
	s.visited[realPath] = true

	// Check if this directory is a git repo
	gitDir := filepath.Join(realPath, ".git")
	if _, err := os.Stat(gitDir); err == nil {
		// This is a git repo
		repo := models.Repository{
			Name: relativePath,
			Path: realPath,
		}
		*repos = append(*repos, repo)
		// Don't recurse into .git, but do continue scanning siblings
		// Actually, we should return here to avoid scanning inside the repo
		return
	}

	// Read directory contents
	entries, err := os.ReadDir(realPath)
	if err != nil {
		return
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		// Skip hidden directories and .git
		if entry.Name()[0] == '.' {
			continue
		}

		childPath := filepath.Join(realPath, entry.Name())
		childRelPath := filepath.Join(relativePath, entry.Name())

		// Resolve symlinks for the child
		childRealPath, err := filepath.EvalSymlinks(childPath)
		if err != nil {
			continue
		}

		// Skip if we've already visited this real path (handles symlink loops)
		if s.visited[childRealPath] {
			continue
		}

		// Recurse
		s.scan(childRealPath, childRelPath, repos)
	}
}
