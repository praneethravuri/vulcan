package catalog

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed tools.json
var toolsJSON []byte

type File struct {
	Count int       `json:"count"`
	Tools []RawTool `json:"tools"`
}

type RawTool struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Category    string   `json:"category"`
	Categories  []string `json:"categories"`
}

func Load() (File, error) {
	var f File
	if err := json.Unmarshal(toolsJSON, &f); err != nil {
		return File{}, fmt.Errorf("parse catalog: %w", err)
	}
	if f.Count != len(f.Tools) {
		return File{}, fmt.Errorf("catalog count mismatch: header %d vs tools %d", f.Count, len(f.Tools))
	}
	if f.Count < 1 {
		return File{}, fmt.Errorf("catalog is empty")
	}
	return f, nil
}
