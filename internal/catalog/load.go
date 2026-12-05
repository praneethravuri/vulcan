package catalog

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed tools.json
var toolsJSON []byte

// File is the on-disk / embedded catalog document.
type File struct {
	Schema string     `json:"schema"`
	Source string     `json:"source"`
	Count  int        `json:"count"`
	Tools  []RawTool  `json:"tools"`
}

// RawTool is one catalog entry before Run handlers are wired.
type RawTool struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Category    string   `json:"category"`
	Categories  []string `json:"categories"`
	Status      string   `json:"status"`
}

// Load parses the embedded agent-tools catalog.
func Load() (File, error) {
	var f File
	if err := json.Unmarshal(toolsJSON, &f); err != nil {
		return File{}, fmt.Errorf("parse catalog: %w", err)
	}
	if f.Count != len(f.Tools) {
		return File{}, fmt.Errorf("catalog count mismatch: header %d vs tools %d", f.Count, len(f.Tools))
	}
	if f.Count != 547 {
		return File{}, fmt.Errorf("expected 547 tools, got %d", f.Count)
	}
	return f, nil
}
