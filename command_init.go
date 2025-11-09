package main

import (
	"fmt"
)

// InitCommand initializes a new repository
type InitCommand struct {
	path string
}

// NewInitCommand creates a new init command
func NewInitCommand(args []string) (*InitCommand, error) {
	path := "."
	if len(args) > 0 {
		path = args[0]
	}

	return &InitCommand{path: path}, nil
}

// Validate checks if the command arguments are valid
func (c *InitCommand) Validate() error {
	return nil
}

// Execute runs the init command
func (c *InitCommand) Execute() error {
	if err := c.Validate(); err != nil {
		return err
	}

	repo, err := InitRepository(c.path)
	if err != nil {
		return err
	}

	fmt.Printf("Initialized empty Gitter repository in %s\n", repo.GitterDir)
	return nil
}
