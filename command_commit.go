package main

import (
	"fmt"
	"os"
	"os/user"
	"sort"
	"time"
)

// CommitCommand records changes to the repository
type CommitCommand struct {
	BaseCommand
	message string
}

// NewCommitCommand creates a new commit command
func NewCommitCommand(args []string) (*CommitCommand, error) {
	base, err := NewBaseCommand()
	if err != nil {
		return nil, err
	}

	cmd := &CommitCommand{BaseCommand: *base}

	// Parse -m flag
	for i := 0; i < len(args); i++ {
		if args[i] == "-m" {
			if i+1 < len(args) {
				cmd.message = args[i+1]
				i++
			} else {
				return nil, fmt.Errorf("option '-m' requires a value")
			}
		}
	}

	return cmd, nil
}

// Validate checks if the command arguments are valid
func (c *CommitCommand) Validate() error {
	if c.message == "" {
		return fmt.Errorf("commit message required\nUsage: gitter commit -m <message>")
	}
	return nil
}

// Execute runs the commit command
func (c *CommitCommand) Execute() error {
	if err := c.Validate(); err != nil {
		return err
	}

	// Load index
	index, err := LoadIndex(c.repo.Path(IndexFile))
	if err != nil {
		return fmt.Errorf("failed to load index: %w", err)
	}

	if index.IsEmpty() {
		return fmt.Errorf("nothing to commit\nUse 'gitter add' to add files to staging area")
	}

	// Create tree from index
	treeHash, err := c.createTreeFromIndex(index)
	if err != nil {
		return fmt.Errorf("failed to create tree: %w", err)
	}

	// Get current branch
	branch, err := c.repo.GetCurrentBranch()
	if err != nil {
		return fmt.Errorf("failed to get current branch: %w", err)
	}

	// Get parent commit
	parentCommit, _ := c.repo.GetBranchCommit(branch)

	// Get author information
	author, err := getAuthor()
	if err != nil {
		return fmt.Errorf("failed to get author: %w", err)
	}

	// Create commit object
	commit := &Commit{
		Tree:      treeHash,
		Parent:    parentCommit,
		Author:    author,
		Timestamp: time.Now(),
		Message:   c.message,
	}

	// Write commit
	commitHash, err := WriteCommit(c.repo, commit)
	if err != nil {
		return fmt.Errorf("failed to write commit: %w", err)
	}

	// Update branch reference
	if err := c.repo.SetBranchCommit(branch, commitHash); err != nil {
		return fmt.Errorf("failed to update branch: %w", err)
	}

	// Print success message
	filesChanged := len(index.Entries)
	fmt.Printf("[%s %s] %s\n", branch, commitHash[:7], c.message)
	fmt.Printf(" %d file(s) changed\n", filesChanged)

	return nil
}

// createTreeFromIndex creates a tree object from the current index
func (c *CommitCommand) createTreeFromIndex(index *Index) (string, error) {
	entries := index.GetSortedEntries()

	treeEntries := make([]*TreeEntry, len(entries))
	for i, entry := range entries {
		treeEntries[i] = &TreeEntry{
			Mode: entry.FileMode,
			Path: entry.Path,
			Hash: entry.Hash,
		}
	}

	tree := &Tree{Entries: treeEntries}
	return WriteTree(c.repo, tree)
}

// getAuthor returns the author string for commits
func getAuthor() (string, error) {
	// Try to get from environment
	if name := os.Getenv("GITTER_AUTHOR_NAME"); name != "" {
		email := os.Getenv("GITTER_AUTHOR_EMAIL")
		if email == "" {
			email = "user@example.com"
		}
		return fmt.Sprintf("%s <%s>", name, email), nil
	}

	// Fall back to system user
	u, err := user.Current()
	if err != nil {
		return "Unknown <unknown@example.com>", nil
	}

	hostname, _ := os.Hostname()
	if hostname == "" {
		hostname = "localhost"
	}

	return fmt.Sprintf("%s <%s@%s>", u.Username, u.Username, hostname), nil
}

// countFiles counts files in a tree recursively
func (c *CommitCommand) countFiles(treeHash string) (int, error) {
	tree, err := ReadTree(c.repo, treeHash)
	if err != nil {
		return 0, err
	}
	return len(tree.Entries), nil
}

// getChangedFiles returns files that changed between two trees
func (c *CommitCommand) getChangedFiles(oldTree, newTree string) ([]string, error) {
	if oldTree == "" {
		// All files are new
		tree, err := ReadTree(c.repo, newTree)
		if err != nil {
			return nil, err
		}
		files := make([]string, len(tree.Entries))
		for i, entry := range tree.Entries {
			files[i] = entry.Path
		}
		sort.Strings(files)
		return files, nil
	}

	// Compare trees
	oldTreeObj, err := ReadTree(c.repo, oldTree)
	if err != nil {
		return nil, err
	}

	newTreeObj, err := ReadTree(c.repo, newTree)
	if err != nil {
		return nil, err
	}

	oldFiles := make(map[string]string)
	for _, entry := range oldTreeObj.Entries {
		oldFiles[entry.Path] = entry.Hash
	}

	changed := make([]string, 0)
	for _, entry := range newTreeObj.Entries {
		if oldHash, exists := oldFiles[entry.Path]; !exists || oldHash != entry.Hash {
			changed = append(changed, entry.Path)
		}
	}

	sort.Strings(changed)
	return changed, nil
}
