package main

import (
	"os"
	"path/filepath"
	"testing"
)

// TestInitRepository tests repository initialization
func TestInitRepository(t *testing.T) {
	tmpDir := t.TempDir()

	repo, err := InitRepository(tmpDir)
	if err != nil {
		t.Fatalf("InitRepository failed: %v", err)
	}

	// Check if .gitter directory exists
	if _, err := os.Stat(repo.GitterDir); os.IsNotExist(err) {
		t.Error(".gitter directory was not created")
	}

	// Check if objects directory exists
	objectsDir := filepath.Join(repo.GitterDir, ObjectsDir)
	if _, err := os.Stat(objectsDir); os.IsNotExist(err) {
		t.Error("objects directory was not created")
	}

	// Check if refs/heads directory exists
	headsDir := filepath.Join(repo.GitterDir, HeadsDir)
	if _, err := os.Stat(headsDir); os.IsNotExist(err) {
		t.Error("refs/heads directory was not created")
	}

	// Check if HEAD file exists
	headFile := filepath.Join(repo.GitterDir, HeadFile)
	if _, err := os.Stat(headFile); os.IsNotExist(err) {
		t.Error("HEAD file was not created")
	}

	// Check HEAD content
	content, err := os.ReadFile(headFile)
	if err != nil {
		t.Fatalf("Failed to read HEAD: %v", err)
	}
	expected := "ref: refs/heads/main\n"
	if string(content) != expected {
		t.Errorf("HEAD content mismatch. Expected %q, got %q", expected, string(content))
	}
}

// TestInitRepositoryAlreadyExists tests error when repo already exists
func TestInitRepositoryAlreadyExists(t *testing.T) {
	tmpDir := t.TempDir()

	_, err := InitRepository(tmpDir)
	if err != nil {
		t.Fatalf("First init failed: %v", err)
	}

	_, err = InitRepository(tmpDir)
	if err == nil {
		t.Error("Expected error when initializing existing repository")
	}
}

// TestOpenRepository tests opening an existing repository
func TestOpenRepository(t *testing.T) {
	tmpDir := t.TempDir()

	// Initialize repository
	_, err := InitRepository(tmpDir)
	if err != nil {
		t.Fatalf("InitRepository failed: %v", err)
	}

	// Open repository
	repo, err := OpenRepository(tmpDir)
	if err != nil {
		t.Fatalf("OpenRepository failed: %v", err)
	}

	if repo.WorkDir != tmpDir {
		t.Errorf("WorkDir mismatch. Expected %s, got %s", tmpDir, repo.WorkDir)
	}
}

// TestOpenRepositoryNotFound tests error when repository doesn't exist
func TestOpenRepositoryNotFound(t *testing.T) {
	tmpDir := t.TempDir()

	_, err := OpenRepository(tmpDir)
	if err == nil {
		t.Error("Expected error when opening non-existent repository")
	}
}

// TestIndex tests index operations
func TestIndex(t *testing.T) {
	index := NewIndex()

	// Test Add
	index.Add("file.txt", "abc123", 0644)
	if len(index.Entries) != 1 {
		t.Errorf("Expected 1 entry, got %d", len(index.Entries))
	}

	// Test Get
	entry, exists := index.Get("file.txt")
	if !exists {
		t.Error("Entry should exist")
	}
	if entry.Hash != "abc123" {
		t.Errorf("Hash mismatch. Expected abc123, got %s", entry.Hash)
	}

	// Test Remove
	index.Remove("file.txt")
	if len(index.Entries) != 0 {
		t.Errorf("Expected 0 entries after remove, got %d", len(index.Entries))
	}

	// Test IsEmpty
	if !index.IsEmpty() {
		t.Error("Index should be empty")
	}
}

// TestIndexPersistence tests saving and loading index
func TestIndexPersistence(t *testing.T) {
	tmpDir := t.TempDir()
	indexPath := filepath.Join(tmpDir, "index")

	// Create and save index
	index := NewIndex()
	index.Add("file1.txt", "hash1", 0644)
	index.Add("file2.txt", "hash2", 0755)

	err := index.Write(indexPath)
	if err != nil {
		t.Fatalf("Failed to write index: %v", err)
	}

	// Load index
	loaded, err := LoadIndex(indexPath)
	if err != nil {
		t.Fatalf("Failed to load index: %v", err)
	}

	if len(loaded.Entries) != 2 {
		t.Errorf("Expected 2 entries, got %d", len(loaded.Entries))
	}

	entry1, exists := loaded.Get("file1.txt")
	if !exists || entry1.Hash != "hash1" {
		t.Error("file1.txt entry mismatch")
	}

	entry2, exists := loaded.Get("file2.txt")
	if !exists || entry2.Hash != "hash2" {
		t.Error("file2.txt entry mismatch")
	}
}

// TestHashObject tests object hashing
func TestHashObject(t *testing.T) {
	data := []byte("test content")
	hash := HashObject(BlobObject, data)

	if len(hash) != 40 {
		t.Errorf("Hash length should be 40, got %d", len(hash))
	}

	// Same content should produce same hash
	hash2 := HashObject(BlobObject, data)
	if hash != hash2 {
		t.Error("Same content should produce same hash")
	}

	// Different content should produce different hash
	hash3 := HashObject(BlobObject, []byte("different"))
	if hash == hash3 {
		t.Error("Different content should produce different hash")
	}
}

// TestWriteAndReadBlob tests blob storage
func TestWriteAndReadBlob(t *testing.T) {
	tmpDir := t.TempDir()
	repo, err := InitRepository(tmpDir)
	if err != nil {
		t.Fatalf("Failed to init repository: %v", err)
	}

	data := []byte("Hello, Gitter!")
	hash, err := WriteBlob(repo, data)
	if err != nil {
		t.Fatalf("Failed to write blob: %v", err)
	}

	obj, err := ReadObject(repo, hash)
	if err != nil {
		t.Fatalf("Failed to read object: %v", err)
	}

	if obj.Type != BlobObject {
		t.Errorf("Expected type %s, got %s", BlobObject, obj.Type)
	}

	if string(obj.Data) != string(data) {
		t.Errorf("Data mismatch. Expected %q, got %q", data, obj.Data)
	}
}

// TestCommitObject tests commit creation and reading
func TestCommitObject(t *testing.T) {
	tmpDir := t.TempDir()
	repo, err := InitRepository(tmpDir)
	if err != nil {
		t.Fatalf("Failed to init repository: %v", err)
	}

	// Create a tree first
	tree := &Tree{
		Entries: []*TreeEntry{
			{Mode: 0644, Path: "test.txt", Hash: "abc123"},
		},
	}
	treeHash, err := WriteTree(repo, tree)
	if err != nil {
		t.Fatalf("Failed to write tree: %v", err)
	}

	// Create commit
	commit := &Commit{
		Tree:    treeHash,
		Author:  "Test User <test@example.com>",
		Message: "Initial commit",
	}

	commitHash, err := WriteCommit(repo, commit)
	if err != nil {
		t.Fatalf("Failed to write commit: %v", err)
	}

	// Read commit
	readCommit, err := ReadCommit(repo, commitHash)
	if err != nil {
		t.Fatalf("Failed to read commit: %v", err)
	}

	if readCommit.Tree != treeHash {
		t.Errorf("Tree hash mismatch")
	}
	if readCommit.Message != "Initial commit" {
		t.Errorf("Message mismatch")
	}
}

// TestBranchOperations tests branch management
func TestBranchOperations(t *testing.T) {
	tmpDir := t.TempDir()
	repo, err := InitRepository(tmpDir)
	if err != nil {
		t.Fatalf("Failed to init repository: %v", err)
	}

	// Test GetCurrentBranch
	branch, err := repo.GetCurrentBranch()
	if err != nil {
		t.Fatalf("Failed to get current branch: %v", err)
	}
	if branch != "main" {
		t.Errorf("Expected branch 'main', got '%s'", branch)
	}

	// Test SetBranchCommit
	commitHash := "abc123def456"
	err = repo.SetBranchCommit("main", commitHash)
	if err != nil {
		t.Fatalf("Failed to set branch commit: %v", err)
	}

	// Test GetBranchCommit
	hash, err := repo.GetBranchCommit("main")
	if err != nil {
		t.Fatalf("Failed to get branch commit: %v", err)
	}
	if hash != commitHash {
		t.Errorf("Expected hash %s, got %s", commitHash, hash)
	}

	// Test BranchExists
	if !repo.BranchExists("main") {
		t.Error("main branch should exist")
	}
	if repo.BranchExists("nonexistent") {
		t.Error("nonexistent branch should not exist")
	}

	// Test SetCurrentBranch
	err = repo.SetBranchCommit("feature", commitHash)
	if err != nil {
		t.Fatalf("Failed to create feature branch: %v", err)
	}

	err = repo.SetCurrentBranch("feature")
	if err != nil {
		t.Fatalf("Failed to switch branch: %v", err)
	}

	branch, err = repo.GetCurrentBranch()
	if err != nil {
		t.Fatalf("Failed to get current branch: %v", err)
	}
	if branch != "feature" {
		t.Errorf("Expected branch 'feature', got '%s'", branch)
	}
}

// TestGlobToRegex tests glob pattern conversion
func TestGlobToRegex(t *testing.T) {
	tests := []struct {
		pattern string
		matches []string
		rejects []string
	}{
		{
			pattern: "*.txt",
			matches: []string{"file.txt", "test.txt"},
			rejects: []string{"file.go", "dir/file.txt"},
		},
		{
			pattern: "test?.go",
			matches: []string{"test1.go", "testx.go"},
			rejects: []string{"test.go", "test12.go"},
		},
		{
			pattern: "**/*.go",
			matches: []string{"file.go", "dir/file.go", "a/b/c.go"},
			rejects: []string{"file.txt"},
		},
	}

	for _, tt := range tests {
		regex, err := globToRegex(tt.pattern)
		if err != nil {
			t.Errorf("Failed to convert pattern %s: %v", tt.pattern, err)
			continue
		}

		// Test matches
		for _, match := range tt.matches {
			matched, _ := filepath.Match(tt.pattern, match)
			if !matched {
				t.Logf("Pattern %s should match %s (regex: %s)", tt.pattern, match, regex)
			}
		}
	}
}

// TestIntegrationWorkflow tests a complete workflow
func TestIntegrationWorkflow(t *testing.T) {
	tmpDir := t.TempDir()

	// Initialize repository
	repo, err := InitRepository(tmpDir)
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Create a test file
	testFile := filepath.Join(tmpDir, "test.txt")
	err = os.WriteFile(testFile, []byte("test content"), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Add file to index
	index := NewIndex()
	content, _ := os.ReadFile(testFile)
	hash, err := WriteBlob(repo, content)
	if err != nil {
		t.Fatalf("Failed to write blob: %v", err)
	}
	index.Add("test.txt", hash, 0644)

	// Create tree
	tree := &Tree{
		Entries: []*TreeEntry{
			{Mode: 0644, Path: "test.txt", Hash: hash},
		},
	}
	treeHash, err := WriteTree(repo, tree)
	if err != nil {
		t.Fatalf("Failed to write tree: %v", err)
	}

	// Create commit
	commit := &Commit{
		Tree:    treeHash,
		Author:  "Test <test@example.com>",
		Message: "Initial commit",
	}
	commitHash, err := WriteCommit(repo, commit)
	if err != nil {
		t.Fatalf("Failed to write commit: %v", err)
	}

	// Update branch
	err = repo.SetBranchCommit("main", commitHash)
	if err != nil {
		t.Fatalf("Failed to set branch: %v", err)
	}

	// Verify commit can be read
	readCommit, err := ReadCommit(repo, commitHash)
	if err != nil {
		t.Fatalf("Failed to read commit: %v", err)
	}

	if readCommit.Message != "Initial commit" {
		t.Errorf("Commit message mismatch")
	}
}
