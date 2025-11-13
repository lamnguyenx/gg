package indexer

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/lamnguyenx/gg/git"
	"github.com/lamnguyenx/gg/models"
	"github.com/lamnguyenx/gg/scanner"
)

const indexFile = "index.json"

var stalenessWarningShown = false

// Indexer manages the persistent repository index
type Indexer struct {
	indexPath string
}

// New creates a new indexer
func New() (*Indexer, error) {
	var indexPath string

	// Check for GG_CONFIG_DIR environment variable (for testing)
	if customDir := os.Getenv("GG_CONFIG_DIR"); customDir != "" {
		indexPath = filepath.Join(customDir, indexFile)
	} else {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		indexPath = filepath.Join(home, ".config/gg", indexFile)
	}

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
