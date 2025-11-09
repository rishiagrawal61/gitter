package main

import (
	"fmt"
)

// LogCommand shows commit history
type LogCommand struct {
	BaseCommand
}

// NewLogCommand creates a new log command
func NewLogCommand(args []string) (*LogCommand, error) {
	base, err := NewBaseCommand()
	if err != nil {
		return nil, err
	}

	return &LogCommand{BaseCommand: *base}, nil
}

// Validate checks if the command arguments are valid
func (c *LogCommand) Validate() error {
	return nil
}

// Execute runs the log command
func (c *LogCommand) Execute() error {
	if err := c.Validate(); err != nil {
		return err
	}

	// Get current branch
	branch, err := c.repo.GetCurrentBranch()
	if err != nil {
		return fmt.Errorf("failed to get current branch: %w", err)
	}

	// Get current commit
	commitHash, err := c.repo.GetBranchCommit(branch)
	if err != nil {
		return fmt.Errorf("failed to get branch commit: %w", err)
	}

	if commitHash == "" {
		fmt.Println("No commits yet")
		return nil
	}

	// Walk commit history
	count := 0
	for commitHash != "" {
		commit, err := ReadCommit(c.repo, commitHash)
		if err != nil {
			return fmt.Errorf("failed to read commit %s: %w", commitHash, err)
		}

		// Print commit information
		fmt.Printf("\033[33mcommit %s\033[0m\n", commitHash)
		fmt.Printf("Author: %s\n", commit.Author)
		fmt.Printf("Date:   %s\n", commit.Timestamp.Format("Mon Jan 2 15:04:05 2006 -0700"))
		fmt.Println()
		fmt.Printf("    %s\n", commit.Message)
		fmt.Println()

		commitHash = commit.Parent
		count++

		// Safety limit to prevent infinite loops
		if count > 10000 {
			fmt.Println("(history truncated)")
			break
		}
	}

	return nil
}
