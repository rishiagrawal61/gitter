package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

// StatusCommand shows the working tree status
type StatusCommand struct {
	BaseCommand
}

// NewStatusCommand creates a new status command
func NewStatusCommand(args []string) (*StatusCommand, error) {
	base, err := NewBaseCommand()
	if err != nil {
		return nil, err
	}

	return &StatusCommand{BaseCommand: *base}, nil
}

// Validate checks if the command arguments are valid
func (c *StatusCommand) Validate() error {
	return nil
}

// Execute runs the status command
func (c *StatusCommand) Execute() error {
	if err := c.Validate(); err != nil {
		return err
	}

	// Get current branch
	branch, err := c.repo.GetCurrentBranch()
	if err != nil {
		fmt.Println("HEAD detached")
	} else {
		fmt.Printf("On branch %s\n", branch)
	}

	// Check if there are commits
	hasCommits := false
	if branch != "" {
		commit, _ := c.repo.GetBranchCommit(branch)
		hasCommits = commit != ""
	}

	if !hasCommits {
		fmt.Println("\nNo commits yet")
	}

	// Load index
	index, err := LoadIndex(c.repo.Path(IndexFile))
	if err != nil {
		return fmt.Errorf("failed to load index: %w", err)
	}

	// Get working directory files
	workingFiles := make(map[string]bool)
	_ = filepath.WalkDir(c.repo.WorkDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			// Skip directories we can't access (like .Trash on macOS)
			if d != nil && d.IsDir() {
				return filepath.SkipDir
			}
			// Skip files we can't access
			return nil
		}

		// Skip .gitter directory
		if d.IsDir() && d.Name() == GitterDir {
			return filepath.SkipDir
		}

		// Skip hidden directories (., .., .DS_Store, .Trash, etc.)
		if d.IsDir() && len(d.Name()) > 0 && d.Name()[0] == '.' && d.Name() != "." && d.Name() != ".." {
			return filepath.SkipDir
		}

		if !d.IsDir() {
			relPath, err := filepath.Rel(c.repo.WorkDir, path)
			if err != nil {
				return nil // Skip files with path issues
			}
			// Skip hidden files
			if len(relPath) > 0 && relPath[0] != '.' {
				workingFiles[relPath] = true
			}
		}

		return nil
	})
	// Note: err might be nil even if some directories were skipped
	// This is OK - we just skip inaccessible directories

	// Categorize files
	staged := make([]string, 0)
	modified := make([]string, 0)
	deleted := make([]string, 0)
	untracked := make([]string, 0)

	// Check staged files
	for path, entry := range index.Entries {
		staged = append(staged, path)

		// Check if file is modified
		if _, exists := workingFiles[path]; exists {
			content, err := os.ReadFile(c.repo.WorkPath(path))
			if err == nil {
				currentHash := HashObject(BlobObject, content)
				if currentHash != entry.Hash {
					modified = append(modified, path)
				}
			}
			delete(workingFiles, path)
		} else {
			deleted = append(deleted, path)
		}
	}

	// Remaining files are untracked
	for path := range workingFiles {
		untracked = append(untracked, path)
	}

	// Sort all lists
	sort.Strings(staged)
	sort.Strings(modified)
	sort.Strings(deleted)
	sort.Strings(untracked)

	// Print status
	if len(staged) > 0 {
		fmt.Println("\nChanges to be committed:")
		fmt.Println("  (use \"gitter reset HEAD~\" to unstage)")
		fmt.Println()
		for _, path := range staged {
			// Check if it's also deleted
			isDeleted := false
			for _, del := range deleted {
				if del == path {
					isDeleted = true
					break
				}
			}
			if !isDeleted {
				fmt.Printf("        \033[32mnew file:   %s\033[0m\n", path)
			}
		}
	}

	if len(modified) > 0 {
		fmt.Println("\nChanges not staged for commit:")
		fmt.Println("  (use \"gitter add <file>...\" to update what will be committed)")
		fmt.Println()
		for _, path := range modified {
			fmt.Printf("        \033[31mmodified:   %s\033[0m\n", path)
		}
	}

	if len(deleted) > 0 {
		if len(modified) == 0 {
			fmt.Println("\nChanges not staged for commit:")
			fmt.Println("  (use \"gitter add <file>...\" to update what will be committed)")
			fmt.Println()
		}
		for _, path := range deleted {
			fmt.Printf("        \033[31mdeleted:    %s\033[0m\n", path)
		}
	}

	if len(untracked) > 0 {
		fmt.Println("\nUntracked files:")
		fmt.Println("  (use \"gitter add <file>...\" to include in what will be committed)")
		fmt.Println()
		for _, path := range untracked {
			fmt.Printf("        \033[31m%s\033[0m\n", path)
		}
	}

	if len(staged) == 0 && len(modified) == 0 && len(deleted) == 0 && len(untracked) == 0 {
		if hasCommits {
			fmt.Println("\nnothing to commit, working tree clean")
		} else {
			fmt.Println("\nnothing to commit (create/copy files and use \"gitter add\" to track)")
		}
	} else if len(staged) == 0 && (len(modified) > 0 || len(deleted) > 0 || len(untracked) > 0) {
		fmt.Println("\nno changes added to commit (use \"gitter add\" and/or \"gitter commit -m\")")
	}

	return nil
}
