package finder

import (
	"strings"

	"github.com/lamnguyenx/gg/models"
)

// Finder provides fuzzy search functionality
type Finder struct {
	repos []models.Repository
}

// New creates a new finder with indexed repos
func New(repos []models.Repository) *Finder {
	return &Finder{repos: repos}
}

// Search filters repos by query using simple substring matching
func (f *Finder) Search(query string) []models.Repository {
	if query == "" {
		return f.repos
	}

	query = strings.ToLower(query)
	var results []models.Repository

	for _, repo := range f.repos {
		// Match against repo name
		if strings.Contains(strings.ToLower(repo.Name), query) {
			results = append(results, repo)
			continue
		}
		// Match against path
		if strings.Contains(strings.ToLower(repo.Path), query) {
			results = append(results, repo)
		}
	}

	return results
}
