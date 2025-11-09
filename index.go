package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

// IndexEntry represents a file in the staging area
type IndexEntry struct {
	Path     string `json:"path"`
	Hash     string `json:"hash"`
	FileMode int    `json:"mode"`
}

// Index represents the staging area
type Index struct {
	Entries map[string]*IndexEntry `json:"entries"`
}

// NewIndex creates a new empty index
func NewIndex() *Index {
	return &Index{
		Entries: make(map[string]*IndexEntry),
	}
}

// LoadIndex reads the index from disk
func LoadIndex(path string) (*Index, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return NewIndex(), nil
		}
		return nil, fmt.Errorf("failed to read index: %w", err)
	}

	var index Index
	if err := json.Unmarshal(data, &index); err != nil {
		return nil, fmt.Errorf("failed to parse index: %w", err)
	}

	if index.Entries == nil {
		index.Entries = make(map[string]*IndexEntry)
	}

	return &index, nil
}

// Write saves the index to disk
func (i *Index) Write(path string) error {
	data, err := json.MarshalIndent(i, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to serialize index: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write index: %w", err)
	}

	return nil
}

// Add adds or updates an entry in the index
func (i *Index) Add(path, hash string, mode int) {
	i.Entries[path] = &IndexEntry{
		Path:     path,
		Hash:     hash,
		FileMode: mode,
	}
}

// Remove removes an entry from the index
func (i *Index) Remove(path string) {
	delete(i.Entries, path)
}

// Get retrieves an entry from the index
func (i *Index) Get(path string) (*IndexEntry, bool) {
	entry, exists := i.Entries[path]
	return entry, exists
}

// GetSortedEntries returns all entries sorted by path
func (i *Index) GetSortedEntries() []*IndexEntry {
	entries := make([]*IndexEntry, 0, len(i.Entries))
	for _, entry := range i.Entries {
		entries = append(entries, entry)
	}

	sort.Slice(entries, func(a, b int) bool {
		return entries[a].Path < entries[b].Path
	})

	return entries
}

// Clear removes all entries from the index
func (i *Index) Clear() {
	i.Entries = make(map[string]*IndexEntry)
}

// IsEmpty returns true if the index has no entries
func (i *Index) IsEmpty() bool {
	return len(i.Entries) == 0
}
