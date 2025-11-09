package main

// HelpCommand displays help information
type HelpCommand struct {
	command string
}

// NewHelpCommand creates a new help command
func NewHelpCommand(args []string) (*HelpCommand, error) {
	cmd := &HelpCommand{}
	if len(args) > 0 {
		cmd.command = args[0]
	}
	return cmd, nil
}

// Validate checks if the command arguments are valid
func (c *HelpCommand) Validate() error {
	return nil
}

// Execute runs the help command
func (c *HelpCommand) Execute() error {
	printHelp(c.command)
	return nil
}
