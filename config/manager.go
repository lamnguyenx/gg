package config

import (
	"os"
	"path/filepath"

	"github.com/lamnguyenx/gg/models"
	"github.com/pelletier/go-toml/v2"
)

const configDir = ".config/gg"
const configFile = "dirs.toml"

// Manager handles loading and saving configuration
type Manager struct {
	configPath string
}

// New creates a new config manager
func New() (*Manager, error) {
	var configPath string

	// Check for GG_CONFIG_DIR environment variable (for testing)
	if customDir := os.Getenv("GG_CONFIG_DIR"); customDir != "" {
		configPath = filepath.Join(customDir, configFile)
	} else {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		configPath = filepath.Join(home, configDir, configFile)
	}

	return &Manager{configPath: configPath}, nil
}

// Load reads the config from disk
func (m *Manager) Load() (*models.Config, error) {
	data, err := os.ReadFile(m.configPath)
	if err != nil {
		if os.IsNotExist(err) {
			// Return empty config if file doesn't exist
			return &models.Config{Directories: []models.Directory{}}, nil
		}
		return nil, err
	}

	var cfg models.Config
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

// Save writes the config to disk
func (m *Manager) Save(cfg *models.Config) error {
	// Ensure directory exists
	dir := filepath.Dir(m.configPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	data, err := toml.Marshal(cfg)
	if err != nil {
		return err
	}

	return os.WriteFile(m.configPath, data, 0644)
}

// AddDirectory adds a new directory to config
func (m *Manager) AddDirectory(path string) error {
	cfg, err := m.Load()
	if err != nil {
		return err
	}

	// Check if already exists
	for _, d := range cfg.Directories {
		if d.Path == path {
			return nil // already exists
		}
	}

	cfg.Directories = append(cfg.Directories, models.Directory{Path: path})
	return m.Save(cfg)
}

// RemoveDirectory removes a directory from config
func (m *Manager) RemoveDirectory(path string) error {
	cfg, err := m.Load()
	if err != nil {
		return err
	}

	var updated []models.Directory
	for _, d := range cfg.Directories {
		if d.Path != path {
			updated = append(updated, d)
		}
	}

	cfg.Directories = updated
	return m.Save(cfg)
}
