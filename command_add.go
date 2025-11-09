package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
)

// AddCommand adds files to the staging area
type AddCommand struct {
	BaseCommand
	patterns []string
}

// NewAddCommand creates a new add command
func NewAddCommand(args []string) (*AddCommand, error) {
	if len(args) == 0 {
		return nil, fmt.Errorf("nothing specified, nothing added\nUsage: gitter add <pathspec>")
	}

	base, err := NewBaseCommand()
	if err != nil {
		return nil, err
	}

	return &AddCommand{
		BaseCommand: *base,
		patterns:    args,
	}, nil
}

// Validate checks if the command arguments are valid
func (c *AddCommand) Validate() error {
	return nil
}

// Execute runs the add command
func (c *AddCommand) Execute() error {
	if err := c.Validate(); err != nil {
		return err
	}

	index, err := LoadIndex(c.repo.Path(IndexFile))
	if err != nil {
		return fmt.Errorf("failed to load index: %w", err)
	}

	addedCount := 0
	for _, pattern := range c.patterns {
		count, err := c.addPattern(index, pattern)
		if err != nil {
			return err
		}
		addedCount += count
	}

	if err := index.Write(c.repo.Path(IndexFile)); err != nil {
		return fmt.Errorf("failed to write index: %w", err)
	}

	if addedCount == 0 {
		fmt.Println("No files matched the pattern(s)")
	} else {
		fmt.Printf("Added %d file(s) to staging area\n", addedCount)
	}

	return nil
}

// addPattern adds files matching a pattern to the index
func (c *AddCommand) addPattern(index *Index, pattern string) (int, error) {
	// Handle "." specially to add all files
	if pattern == "." {
		return c.addAllFiles(index)
	}

	// Convert glob pattern to regex
	regexPattern, err := globToRegex(pattern)
	if err != nil {
		return 0, fmt.Errorf("invalid pattern %s: %w", pattern, err)
	}

	regex, err := regexp.Compile(regexPattern)
	if err != nil {
		return 0, fmt.Errorf("invalid regex pattern: %w", err)
	}

	count := 0
	_ = filepath.WalkDir(c.repo.WorkDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			// Skip directories/files we can't access
			if d != nil && d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		// Skip .gitter directory
		if d.IsDir() && d.Name() == GitterDir {
			return filepath.SkipDir
		}

		// Skip hidden directories
		if d.IsDir() && len(d.Name()) > 0 && d.Name()[0] == '.' && d.Name() != "." && d.Name() != ".." {
			return filepath.SkipDir
		}

		// Skip directories
		if d.IsDir() {
			return nil
		}

		// Get relative path
		relPath, err := filepath.Rel(c.repo.WorkDir, path)
		if err != nil {
			return nil // Skip files with path issues
		}

		// Skip hidden files
		if len(relPath) > 0 && relPath[0] == '.' {
			return nil
		}

		// Check if path matches pattern
		if regex.MatchString(relPath) || regex.MatchString(filepath.Base(relPath)) {
			if err := c.addFile(index, relPath); err != nil {
				return err
			}
			count++
		}

		return nil
	})

	return count, err
}

// addAllFiles adds all files in the working directory to the index
func (c *AddCommand) addAllFiles(index *Index) (int, error) {
	count := 0
	err := filepath.WalkDir(c.repo.WorkDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Skip .gitter directory
		if d.IsDir() && d.Name() == GitterDir {
			return filepath.SkipDir
		}

		// Skip directories
		if d.IsDir() {
			return nil
		}

		relPath, err := filepath.Rel(c.repo.WorkDir, path)
		if err != nil {
			return err
		}

		if err := c.addFile(index, relPath); err != nil {
			return err
		}
		count++

		return nil
	})

	return count, err
}

// addFile adds a single file to the index
func (c *AddCommand) addFile(index *Index, relPath string) error {
	fullPath := c.repo.WorkPath(relPath)

	// Read file content
	content, err := os.ReadFile(fullPath)
	if err != nil {
		return fmt.Errorf("failed to read file %s: %w", relPath, err)
	}

	// Write blob object
	hash, err := WriteBlob(c.repo, content)
	if err != nil {
		return fmt.Errorf("failed to write blob for %s: %w", relPath, err)
	}

	// Get file mode
	info, err := os.Stat(fullPath)
	if err != nil {
		return fmt.Errorf("failed to stat file %s: %w", relPath, err)
	}

	mode := int(info.Mode().Perm())

	// Add to index
	index.Add(relPath, hash, mode)

	return nil
}

// globToRegex converts a glob pattern to a regex pattern
func globToRegex(pattern string) (string, error) {
	regex := "^"
	for i := 0; i < len(pattern); i++ {
		ch := pattern[i]
		switch ch {
		case '*':
			if i+1 < len(pattern) && pattern[i+1] == '*' {
				regex += ".*"
				i++
			} else {
				regex += "[^/]*"
			}
		case '?':
			regex += "."
		case '.':
			regex += "\\."
		case '/':
			regex += "/"
		default:
			regex += string(ch)
		}
	}
	regex += "$"
	return regex, nil
}
