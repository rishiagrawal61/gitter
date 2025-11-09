package main

import (
	"fmt"
	"os"
	"path/filepath"
)

const (
	GitterDir  = ".gitter"
	ObjectsDir = "objects"
	RefsDir    = "refs"
	HeadsDir   = "refs/heads"
	IndexFile  = "index"
	HeadFile   = "HEAD"
	ConfigFile = "config"
)

// Repository represents a Gitter repository
type Repository struct {
	WorkDir   string
	GitterDir string
}

// InitRepository creates a new Gitter repository
func InitRepository(path string) (*Repository, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("failed to get absolute path: %w", err)
	}

	gitterPath := filepath.Join(absPath, GitterDir)

	// Check if repository already exists
	if _, err := os.Stat(gitterPath); err == nil {
		return nil, fmt.Errorf("repository already exists at %s", absPath)
	}

	// Create directory structure
	dirs := []string{
		gitterPath,
		filepath.Join(gitterPath, ObjectsDir),
		filepath.Join(gitterPath, RefsDir),
		filepath.Join(gitterPath, HeadsDir),
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}

	repo := &Repository{
		WorkDir:   absPath,
		GitterDir: gitterPath,
	}

	// Initialize HEAD to point to main branch
	headContent := "ref: refs/heads/main\n"
	if err := os.WriteFile(repo.Path(HeadFile), []byte(headContent), 0644); err != nil {
		return nil, fmt.Errorf("failed to create HEAD file: %w", err)
	}

	// Create empty index
	index := NewIndex()
	if err := index.Write(repo.Path(IndexFile)); err != nil {
		return nil, fmt.Errorf("failed to create index: %w", err)
	}

	return repo, nil
}

// OpenRepository opens an existing repository
func OpenRepository(path string) (*Repository, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("failed to get absolute path: %w", err)
	}

	// Search for .gitter directory in current and parent directories
	currentPath := absPath
	for {
		gitterPath := filepath.Join(currentPath, GitterDir)
		if _, err := os.Stat(gitterPath); err == nil {
			return &Repository{
				WorkDir:   currentPath,
				GitterDir: gitterPath,
			}, nil
		}

		parent := filepath.Dir(currentPath)
		if parent == currentPath {
			break
		}
		currentPath = parent
	}

	return nil, fmt.Errorf("not a gitter repository (or any of the parent directories)")
}

// Path returns the full path for a file within the repository
func (r *Repository) Path(parts ...string) string {
	return filepath.Join(append([]string{r.GitterDir}, parts...)...)
}

// WorkPath returns the full path for a file in the working directory
func (r *Repository) WorkPath(parts ...string) string {
	return filepath.Join(append([]string{r.WorkDir}, parts...)...)
}

// GetCurrentBranch returns the name of the current branch
func (r *Repository) GetCurrentBranch() (string, error) {
	headContent, err := os.ReadFile(r.Path(HeadFile))
	if err != nil {
		return "", fmt.Errorf("failed to read HEAD: %w", err)
	}

	head := string(headContent)
	if len(head) > 16 && head[:16] == "ref: refs/heads/" {
		return head[16 : len(head)-1], nil
	}

	return "", fmt.Errorf("HEAD is detached")
}

// SetCurrentBranch updates HEAD to point to a branch
func (r *Repository) SetCurrentBranch(branch string) error {
	headContent := fmt.Sprintf("ref: refs/heads/%s\n", branch)
	return os.WriteFile(r.Path(HeadFile), []byte(headContent), 0644)
}

// GetBranchCommit returns the commit hash for a branch
func (r *Repository) GetBranchCommit(branch string) (string, error) {
	branchPath := r.Path(HeadsDir, branch)
	content, err := os.ReadFile(branchPath)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", fmt.Errorf("failed to read branch %s: %w", branch, err)
	}
	return string(content[:len(content)-1]), nil
}

// SetBranchCommit sets the commit hash for a branch
func (r *Repository) SetBranchCommit(branch, commit string) error {
	branchPath := r.Path(HeadsDir, branch)

	branchDir := filepath.Dir(branchPath)
	if err := os.MkdirAll(branchDir, 0755); err != nil {
		return fmt.Errorf("failed to create branch directory: %w", err)
	}

	return os.WriteFile(branchPath, []byte(commit+"\n"), 0644)
}

// BranchExists checks if a branch exists
func (r *Repository) BranchExists(branch string) bool {
	_, err := os.Stat(r.Path(HeadsDir, branch))
	return err == nil
}
