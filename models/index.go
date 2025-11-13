package models

import "time"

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
