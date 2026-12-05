package registry

import (
	"context"
	"io"
)

// Status is the implementation state of a catalogued tool.
type Status string

const (
	StatusImplemented Status = "implemented"
	StatusStub        Status = "stub"
)

// Tool is one catalogued tool in the registry.
type Tool struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Category    string   `json:"category"`
	Categories  []string `json:"categories,omitempty"`
	Description string   `json:"description"`
	Status      Status   `json:"status"`
	// Run is nil for stubs.
	Run func(ctx context.Context, in Input) (Output, error) `json:"-"`
}

// Input is the boundary payload for a tool run.
type Input struct {
	Args  []string
	Flags map[string]string
	Stdin io.Reader
}

// Output is the tool result written to the caller.
type Output struct {
	Stdout      string         `json:"stdout,omitempty"`
	ContentType string         `json:"content_type,omitempty"`
	Meta        map[string]any `json:"meta,omitempty"`
}

// Info is the JSON-safe view of a Tool (no Run).
type Info struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Category    string   `json:"category"`
	Categories  []string `json:"categories,omitempty"`
	Description string   `json:"description"`
	Status      Status   `json:"status"`
}

// Info returns the public metadata for a tool.
func (t Tool) Info() Info {
	cats := t.Categories
	if len(cats) == 0 && t.Category != "" {
		cats = []string{t.Category}
	}
	return Info{
		ID:          t.ID,
		Name:        t.Name,
		Category:    t.Category,
		Categories:  cats,
		Description: t.Description,
		Status:      t.Status,
	}
}
