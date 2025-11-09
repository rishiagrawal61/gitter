package main

import (
	"fmt"
)

// ResetCommand resets the current branch to a previous state
type ResetCommand struct {
	BaseCommand
	target string
}

// NewResetCommand creates a new reset command
func NewResetCommand(args []string) (*ResetCommand, error) {
	base, err := NewBaseCommand()
	if err != nil {
		return nil, err
	}

	target := "HEAD~"
	if len(args) > 0 {
		target = args[0]
	}

	return &ResetCommand{
		BaseCommand: *base,
		target:      target,
	}, nil
}

// Validate checks if the command arguments are valid
func (c *ResetCommand) Validate() error {
	if c.target != "HEAD~" && c.target != "HEAD~1" {
		return fmt.Errorf("only HEAD~ is currently supported")
	}
	return nil
}

// Execute runs the reset command
func (c *ResetCommand) Execute() error {
	if err := c.Validate(); err != nil {
		return err
	}

	// Get current branch
	branch, err := c.repo.GetCurrentBranch()
	if err != nil {
		return fmt.Errorf("failed to get current branch: %w", err)
	}

	// Get current commit
	currentCommit, err := c.repo.GetBranchCommit(branch)
	if err != nil {
		return fmt.Errorf("failed to get current commit: %w", err)
	}

	if currentCommit == "" {
		return fmt.Errorf("no commits to reset")
	}

	// Read current commit to get parent
	commit, err := ReadCommit(c.repo, currentCommit)
	if err != nil {
		return fmt.Errorf("failed to read commit: %w", err)
	}

	if commit.Parent == "" {
		return fmt.Errorf("cannot reset: this is the first commit")
	}

	// Update branch to parent commit
	if err := c.repo.SetBranchCommit(branch, commit.Parent); err != nil {
		return fmt.Errorf("failed to reset branch: %w", err)
	}

	fmt.Printf("HEAD is now at %s\n", commit.Parent[:7])
	fmt.Println("Changes from the last commit are kept in your working directory")

	return nil
}
