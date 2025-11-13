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
	Branch     string    // current branch
	LastCommit string    // last commit message (truncated)
	Status     string    // "clean", "dirty", "missing"
	LastUpdate time.Time // when status was last queried
}

// Config represents the application configuration
type Config struct {
	Directories []Directory `toml:"directories"`
}
