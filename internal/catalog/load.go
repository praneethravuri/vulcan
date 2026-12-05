package catalog

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed tools.json
var toolsJSON []byte

type File struct {
	Schema string     `json:"schema"`
	Source string     `json:"source"`
	Count  int        `json:"count"`
	Tools  []RawTool  `json:"tools"`
}

type RawTool struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Category    string   `json:"category"`
	Categories  []string `json:"categories"`
	Status      string   `json:"status"`
}

func Load() (File, error) {
	var f File
	if err := json.Unmarshal(toolsJSON, &f); err != nil {
		return File{}, fmt.Errorf("parse catalog: %w", err)
	}
	if f.Count != len(f.Tools) {
		return File{}, fmt.Errorf("catalog count mismatch: header %d vs tools %d", f.Count, len(f.Tools))
	}
	if f.Count != 539 {
		return File{}, fmt.Errorf("expected 539 tools, got %d", f.Count)
	}
	return f, nil
}
