package main

import (
	"fmt"
)

// Command interface defines the contract for all Gitter commands
type Command interface {
	Execute() error
	Validate() error
}

// NewCommand is a factory function that creates the appropriate command
func NewCommand(name string, args []string) (Command, error) {
	switch name {
	case "init":
		return NewInitCommand(args)
	case "add":
		return NewAddCommand(args)
	case "commit":
		return NewCommitCommand(args)
	case "status":
		return NewStatusCommand(args)
	case "log":
		return NewLogCommand(args)
	case "checkout":
		return NewCheckoutCommand(args)
	case "reset":
		return NewResetCommand(args)
	case "help":
		return NewHelpCommand(args)
	default:
		return nil, fmt.Errorf("unknown command: %s\nRun 'gitter help' for usage", name)
	}
}

// BaseCommand provides common functionality for all commands
type BaseCommand struct {
	repo *Repository
}

// NewBaseCommand initializes a base command with repository access
func NewBaseCommand() (*BaseCommand, error) {
	repo, err := OpenRepository(".")
	if err != nil {
		return nil, err
	}
	return &BaseCommand{repo: repo}, nil
}
