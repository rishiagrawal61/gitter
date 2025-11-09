package main

import (
	"compress/zlib"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

// ObjectType represents the type of Git object
type ObjectType string

const (
	BlobObject   ObjectType = "blob"
	TreeObject   ObjectType = "tree"
	CommitObject ObjectType = "commit"
)

// Object represents a Git object
type Object struct {
	Type ObjectType
	Data []byte
}

// Commit represents a commit object
type Commit struct {
	Tree      string    `json:"tree"`
	Parent    string    `json:"parent,omitempty"`
	Author    string    `json:"author"`
	Timestamp time.Time `json:"timestamp"`
	Message   string    `json:"message"`
}

// TreeEntry represents an entry in a tree object
type TreeEntry struct {
	Mode int    `json:"mode"`
	Path string `json:"path"`
	Hash string `json:"hash"`
}

// Tree represents a tree object
type Tree struct {
	Entries []*TreeEntry `json:"entries"`
}

// HashObject computes the SHA-1 hash of an object
func HashObject(objType ObjectType, data []byte) string {
	content := fmt.Sprintf("%s %d\x00%s", objType, len(data), data)
	hash := sha1.Sum([]byte(content))
	return hex.EncodeToString(hash[:])
}

// WriteObject writes an object to the object database
func WriteObject(repo *Repository, objType ObjectType, data []byte) (string, error) {
	hash := HashObject(objType, data)
	objectPath := repo.Path(ObjectsDir, hash[:2], hash[2:])

	// Check if object already exists
	if _, err := os.Stat(objectPath); err == nil {
		return hash, nil
	}

	// Create directory for object
	if err := os.MkdirAll(filepath.Dir(objectPath), 0755); err != nil {
		return "", fmt.Errorf("failed to create object directory: %w", err)
	}

	// Create temporary file
	tmpFile, err := os.CreateTemp(filepath.Dir(objectPath), "tmp_obj_")
	if err != nil {
		return "", fmt.Errorf("failed to create temporary file: %w", err)
	}
	tmpPath := tmpFile.Name()
	defer os.Remove(tmpPath)

	// Write compressed data
	writer := zlib.NewWriter(tmpFile)
	content := fmt.Sprintf("%s %d\x00", objType, len(data))
	if _, err := writer.Write([]byte(content)); err != nil {
		tmpFile.Close()
		return "", fmt.Errorf("failed to write object header: %w", err)
	}
	if _, err := writer.Write(data); err != nil {
		tmpFile.Close()
		return "", fmt.Errorf("failed to write object data: %w", err)
	}
	if err := writer.Close(); err != nil {
		tmpFile.Close()
		return "", fmt.Errorf("failed to close zlib writer: %w", err)
	}
	if err := tmpFile.Close(); err != nil {
		return "", fmt.Errorf("failed to close temporary file: %w", err)
	}

	// Move to final location
	if err := os.Rename(tmpPath, objectPath); err != nil {
		return "", fmt.Errorf("failed to move object to final location: %w", err)
	}

	return hash, nil
}

// ReadObject reads an object from the object database
func ReadObject(repo *Repository, hash string) (*Object, error) {
	if len(hash) < 3 {
		return nil, fmt.Errorf("invalid hash: too short")
	}

	objectPath := repo.Path(ObjectsDir, hash[:2], hash[2:])
	file, err := os.Open(objectPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open object %s: %w", hash, err)
	}
	defer file.Close()

	reader, err := zlib.NewReader(file)
	if err != nil {
		return nil, fmt.Errorf("failed to create zlib reader: %w", err)
	}
	defer reader.Close()

	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to read object data: %w", err)
	}

	// Parse header
	nullIdx := -1
	for i, b := range data {
		if b == 0 {
			nullIdx = i
			break
		}
	}
	if nullIdx == -1 {
		return nil, fmt.Errorf("invalid object format: no null byte")
	}

	header := string(data[:nullIdx])
	var objType ObjectType
	var size int
	if _, err := fmt.Sscanf(header, "%s %d", &objType, &size); err != nil {
		return nil, fmt.Errorf("invalid object header: %w", err)
	}

	return &Object{
		Type: objType,
		Data: data[nullIdx+1:],
	}, nil
}

// WriteBlob writes a blob object
func WriteBlob(repo *Repository, data []byte) (string, error) {
	return WriteObject(repo, BlobObject, data)
}

// WriteTree writes a tree object
func WriteTree(repo *Repository, tree *Tree) (string, error) {
	data, err := json.Marshal(tree)
	if err != nil {
		return "", fmt.Errorf("failed to serialize tree: %w", err)
	}
	return WriteObject(repo, TreeObject, data)
}

// ReadTree reads a tree object
func ReadTree(repo *Repository, hash string) (*Tree, error) {
	obj, err := ReadObject(repo, hash)
	if err != nil {
		return nil, err
	}

	if obj.Type != TreeObject {
		return nil, fmt.Errorf("object %s is not a tree", hash)
	}

	var tree Tree
	if err := json.Unmarshal(obj.Data, &tree); err != nil {
		return nil, fmt.Errorf("failed to parse tree: %w", err)
	}

	return &tree, nil
}

// WriteCommit writes a commit object
func WriteCommit(repo *Repository, commit *Commit) (string, error) {
	data, err := json.Marshal(commit)
	if err != nil {
		return "", fmt.Errorf("failed to serialize commit: %w", err)
	}
	return WriteObject(repo, CommitObject, data)
}

// ReadCommit reads a commit object
func ReadCommit(repo *Repository, hash string) (*Commit, error) {
	obj, err := ReadObject(repo, hash)
	if err != nil {
		return nil, err
	}

	if obj.Type != CommitObject {
		return nil, fmt.Errorf("object %s is not a commit", hash)
	}

	var commit Commit
	if err := json.Unmarshal(obj.Data, &commit); err != nil {
		return nil, fmt.Errorf("failed to parse commit: %w", err)
	}

	return &commit, nil
}
