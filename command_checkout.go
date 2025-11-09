package main

import (
	"fmt"
)

// CheckoutCommand switches branches or creates new branches
type CheckoutCommand struct {
	BaseCommand
	branchName string
	createNew  bool
}

// NewCheckoutCommand creates a new checkout command
func NewCheckoutCommand(args []string) (*CheckoutCommand, error) {
	base, err := NewBaseCommand()
	if err != nil {
		return nil, err
	}

	cmd := &CheckoutCommand{BaseCommand: *base}

	if len(args) == 0 {
		return nil, fmt.Errorf("branch name required\nUsage: gitter checkout [-b] <branch>")
	}

	// Parse arguments
	i := 0
	for i < len(args) {
		if args[i] == "-b" {
			cmd.createNew = true
			i++
		} else {
			cmd.branchName = args[i]
			i++
		}
	}

	if cmd.branchName == "" {
		return nil, fmt.Errorf("branch name required\nUsage: gitter checkout [-b] <branch>")
	}

	return cmd, nil
}

// Validate checks if the command arguments are valid
func (c *CheckoutCommand) Validate() error {
	if c.branchName == "" {
		return fmt.Errorf("branch name required")
	}

	// Check if branch exists
	exists := c.repo.BranchExists(c.branchName)

	if c.createNew && exists {
		return fmt.Errorf("branch '%s' already exists", c.branchName)
	}

	if !c.createNew && !exists {
		return fmt.Errorf("branch '%s' does not exist\nUse 'gitter checkout -b %s' to create it", c.branchName, c.branchName)
	}

	return nil
}

// Execute runs the checkout command
func (c *CheckoutCommand) Execute() error {
	if err := c.Validate(); err != nil {
		return err
	}

	// Get current branch
	currentBranch, err := c.repo.GetCurrentBranch()
	if err != nil {
		return fmt.Errorf("failed to get current branch: %w", err)
	}

	if c.createNew {
		// Create new branch from current commit
		currentCommit, _ := c.repo.GetBranchCommit(currentBranch)
		if currentCommit != "" {
			if err := c.repo.SetBranchCommit(c.branchName, currentCommit); err != nil {
				return fmt.Errorf("failed to create branch: %w", err)
			}
		}
		fmt.Printf("Switched to a new branch '%s'\n", c.branchName)
	} else {
		if currentBranch == c.branchName {
			fmt.Printf("Already on '%s'\n", c.branchName)
			return nil
		}
		fmt.Printf("Switched to branch '%s'\n", c.branchName)
	}

	// Update HEAD
	if err := c.repo.SetCurrentBranch(c.branchName); err != nil {
		return fmt.Errorf("failed to update HEAD: %w", err)
	}

	return nil
}
