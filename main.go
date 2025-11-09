package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		printHelp("")
		os.Exit(1)
	}

	command := os.Args[1]
	args := os.Args[2:]

	cmd, err := NewCommand(command, args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if err := cmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func printHelp(command string) {
	if command == "" {
		fmt.Println("Gitter - A minimal Git-like version control system")
		fmt.Println("\nUsage: gitter <command> [<args>]")
		fmt.Println("\nCore Commands:")
		fmt.Println("  init                   Initialize a new repository")
		fmt.Println("  add <files>            Add files to staging area")
		fmt.Println("  commit -m <message>    Record changes to the repository")
		fmt.Println("  status                 Show the working tree status")
		fmt.Println("  log                    Show commit history")
		fmt.Println("  checkout <branch>      Switch branches or create new branch")
		fmt.Println("  reset HEAD~            Undo the last commit")
		fmt.Println("  help [command]         Show help for a specific command")
		fmt.Println("\nUse 'gitter help <command>' for more information on a specific command.")
		return
	}

	helpTexts := map[string]string{
		"init": `Usage: gitter init

Initialize a new Gitter repository in the current directory.
Creates a .gitter directory with the necessary structure.

Example:
  gitter init`,

		"add": `Usage: gitter add <pathspec>

Add file contents to the staging area (index).

Arguments:
  <pathspec>    Files to add (supports regex patterns)
  .             Add all files in current directory

Examples:
  gitter add .
  gitter add file.txt
  gitter add *.go`,

		"commit": `Usage: gitter commit -m <message>

Record changes to the repository with a descriptive message.

Options:
  -m <message>    Commit message (required)

Example:
  gitter commit -m "Add new feature"`,

		"status": `Usage: gitter status

Show the working tree status, including staged, modified, and untracked files.

Example:
  gitter status`,

		"log": `Usage: gitter log

Show the commit history for the current branch.

Example:
  gitter log`,

		"checkout": `Usage: gitter checkout [-b] <branch>

Switch branches or create a new branch.

Options:
  -b            Create a new branch

Examples:
  gitter checkout main
  gitter checkout -b feature-branch`,

		"reset": `Usage: gitter reset HEAD~

Reset the current branch to the previous commit.
Keeps changes in working directory but removes the last commit.

Example:
  gitter reset HEAD~`,
	}

	if text, exists := helpTexts[command]; exists {
		fmt.Println(text)
	} else {
		fmt.Printf("Unknown command: %s\n", command)
		printHelp("")
	}
}
