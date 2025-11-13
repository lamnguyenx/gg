package git

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/lamnguyenx/gg/models"
)

// GetStatus queries git status for a repository
func GetStatus(repoPath string) *models.Repository {
	repo := &models.Repository{
		Path:       repoPath,
		LastUpdate: time.Now(),
	}

	// Check if path exists
	if _, err := os.Stat(repoPath); err != nil {
		repo.Status = "missing"
		return repo
	}

	// Check if it's a git repo
	gitDir := filepath.Join(repoPath, ".git")
	if _, err := os.Stat(gitDir); err != nil {
		repo.Status = "error"
		return repo
	}

	// Get branch name
	branch, err := runGit(repoPath, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		repo.Branch = "unknown"
	} else {
		repo.Branch = strings.TrimSpace(branch)
	}

	// Get last commit message
	commit, err := runGit(repoPath, "log", "-1", "--pretty=%B")
	if err != nil {
		repo.LastCommit = ""
	} else {
		msg := strings.TrimSpace(commit)
		if len(msg) > 50 {
			msg = msg[:50] + "..."
		}
		repo.LastCommit = msg
	}

	// Check if dirty
	status, err := runGit(repoPath, "status", "--porcelain")
	if err != nil {
		repo.Status = "error"
		return repo
	}

	if strings.TrimSpace(status) == "" {
		repo.Status = "clean"
	} else {
		repo.Status = "dirty"
	}

	return repo
}

// runGit runs a git command and returns stdout
func runGit(repoPath string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = repoPath

	var out bytes.Buffer
	cmd.Stdout = &out

	if err := cmd.Run(); err != nil {
		return "", err
	}

	return out.String(), nil
}
