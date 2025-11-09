# Gitter - A Git-like Version Control System

Gitter is a minimal yet extensible implementation of Git's core functionality, built from scratch in Go. It helps understand the internal workings of version control systems while providing a functional CLI tool.

## Features

- **Repository Management**: Initialize and manage repositories
- **Staging Area**: Add files with pattern matching support
- **Commits**: Record changes with messages and history
- **Branching**: Create and switch between branches
- **History**: View commit logs
- **Reset**: Undo commits while preserving changes

## Installation

```bash
# Clone or download the repository
git clone <your-repo-url>
cd gitter

# Build the binary
go build -o gitter

# Optionally, install globally
go install
```

## Usage

### Initialize a Repository

```bash
gitter init
```

Creates a `.gitter` directory with the necessary structure for version control.

### Add Files to Staging Area

```bash
# Add all files
gitter add .

# Add specific file
gitter add myfile.txt

# Add files matching pattern
gitter add *.go
gitter add src/**/*.js
```

Supports glob patterns and regex for flexible file selection.

### Check Repository Status

```bash
gitter status
```

Shows:
- Files staged for commit (green)
- Modified files not staged (red)
- Deleted files (red)
- Untracked files (red)

### Commit Changes

```bash
gitter commit -m "Your commit message"
```

Records the current staged changes with a descriptive message.

### View Commit History

```bash
gitter log
```

Displays commit history with:
- Commit hash
- Author information
- Timestamp
- Commit message

### Branch Management

```bash
# Switch to existing branch
gitter checkout main

# Create and switch to new branch
gitter checkout -b feature-branch
```

### Reset Last Commit

```bash
gitter reset HEAD~
```

Removes the last commit but keeps changes in your working directory.

### Get Help

```bash
# General help
gitter help

# Command-specific help
gitter help commit
gitter help add
```

## Architecture

### Project Structure

```
gitter/
├── main.go              # Entry point and help system
├── command.go           # Command interface and factory
├── repository.go        # Repository management
├── index.go             # Staging area (index)
├── objects.go           # Object storage (blobs, trees, commits)
├── commands_init.go     # Init command
├── commands_add.go      # Add command
├── commands_commit.go   # Commit command
├── commands_status.go   # Status command
├── commands_log.go      # Log command
├── commands_checkout.go # Checkout command
├── commands_reset.go    # Reset command
├── commands_help.go     # Help command
└── gitter_test.go       # Comprehensive tests
```

### Core Components

#### 1. Repository Structure

```
.gitter/
├── objects/           # Content-addressable storage
│   └── ab/
│       └── cdef123... # Object files (compressed)
├── refs/
│   └── heads/        # Branch references
│       ├── main
│       └── feature
├── HEAD              # Current branch pointer
└── index             # Staging area (JSON)
```

#### 2. Object Storage

Gitter uses Git's content-addressable storage model:

- **Blobs**: Store file contents
- **Trees**: Store directory structure
- **Commits**: Store commit metadata and tree references

Objects are:
- Hashed using SHA-1
- Compressed using zlib
- Stored in `.gitter/objects/`

#### 3. Index (Staging Area)

The index is stored as JSON and tracks:
- File paths
- Content hashes
- File permissions

#### 4. Command Pattern

All commands implement the `Command` interface:

```go
type Command interface {
    Execute() error
    Validate() error
}
```

This makes adding new commands straightforward.

## Design Principles

### 1. Extensibility

The codebase is designed for easy extension:

- **Command Factory**: New commands are added by implementing the `Command` interface
- **Object Types**: New object types can be added by extending the object storage system
- **Modular Design**: Each component is independent and testable

### 2. Error Handling

- All operations return meaningful errors
- User-friendly error messages with usage hints
- Proper validation before executing operations

### 3. User Feedback

- Clear, colored output for status information
- Progress messages for long operations
- Git-like command responses

### 4. Code Quality

- Comprehensive documentation
- Unit tests for all core functionality
- Integration tests for workflows
- No external dependencies (only Go stdlib)

## Adding New Features

### Example: Adding a New Command

1. Create a new file `commands_<name>.go`
2. Implement the `Command` interface:

```go
type MyCommand struct {
    BaseCommand
    // your fields
}

func NewMyCommand(args []string) (*MyCommand, error) {
    base, err := NewBaseCommand()
    if err != nil {
        return nil, err
    }
    // parse args
    return &MyCommand{BaseCommand: *base}, nil
}

func (c *MyCommand) Validate() error {
    // validate arguments
    return nil
}

func (c *MyCommand) Execute() error {
    // implement logic
    return nil
}
```

3. Add the command to the factory in `command.go`:

```go
case "mycommand":
    return NewMyCommand(args)
```

4. Add help text in `main.go`
5. Write tests in `gitter_test.go`

## Testing

```bash
# Run all tests
go test -v

# Run specific test
go test -v -run TestInitRepository

# Run with coverage
go test -cover

# Generate coverage report
go test -coverprofile=coverage.out
go tool cover -html=coverage.out
```

### Test Coverage

- Repository initialization and opening
- Index operations and persistence
- Object storage (blobs, trees, commits)
- Branch management
- Integration workflows

## Differences from Git

Gitter is a simplified version and has some differences:

1. **Simplified Storage**: Uses JSON for trees/commits instead of Git's binary format
2. **No Working Tree Updates**: Checkout doesn't update working files (symbolic only)
3. **Limited Reset**: Only supports `HEAD~` (one commit back)
4. **No Merge**: Merging branches is not implemented
5. **No Remote**: No push/pull/fetch operations
6. **Simple Branching**: No detached HEAD state

## Environment Variables

```bash
# Set commit author (optional)
export GITTER_AUTHOR_NAME="Your Name"
export GITTER_AUTHOR_EMAIL="you@example.com"
```

If not set, Gitter uses the system username.

## Technical Details

### Object Hashing

Objects are hashed using SHA-1:
```
hash = SHA1(type + " " + size + "\0" + content)
```

### Compression

Objects are compressed using zlib before storage.

### Index Format

The index is stored as JSON:

```json
{
  "entries": {
    "file.txt": {
      "path": "file.txt",
      "hash": "abc123...",
      "mode": 420
    }
  }
}
```

### Commit Format

Commits are stored as JSON objects:

```json
{
  "tree": "tree-hash",
  "parent": "parent-commit-hash",
  "author": "Name <email>",
  "timestamp": "2024-01-01T12:00:00Z",
  "message": "Commit message"
}
```

## Performance Considerations

- Object deduplication through content-addressable storage
- Compressed storage for space efficiency
- Fast status checks using hash comparisons
- No unnecessary file reads

## Future Enhancements

Possible additions to make Gitter more Git-like:

1. **Diff Support**: Show changes between commits
2. **Merge**: Implement three-way merge
3. **Stash**: Temporarily save changes
4. **Tags**: Create named references to commits
5. **Remote Operations**: Push/pull/fetch
6. **Rebase**: Rewrite commit history
7. **Cherry-pick**: Apply specific commits
8. **Submodules**: Nested repositories
9. **Hooks**: Pre-commit, post-commit scripts
10. **Working Tree Updates**: Actually update files on checkout

## Contributing

When contributing:

1. Follow Go best practices
2. Add tests for new features
3. Update documentation
4. Ensure `go fmt` and `go vet` pass
5. Maintain the extensible architecture

## References

- [Git Internals Documentation](https://git-scm.com/book/en/v2/Git-Internals-Plumbing-and-Porcelain)
- [Pro Git Book](https://git-scm.com/book/en/v2)
- [Git Source Code](https://github.com/git/git)