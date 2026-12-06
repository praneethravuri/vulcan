package registry

import (
	"context"
	"io"
)

type Status string

const (
	StatusImplemented Status = "implemented"
	StatusStub        Status = "stub"
	StatusUnavailable Status = "unavailable"
)

type Tool struct {
	ID          string                                              `json:"id"`
	Name        string                                              `json:"name"`
	Category    string                                              `json:"category"`
	Categories  []string                                            `json:"categories,omitempty"`
	Description string                                              `json:"description"`
	Status      Status                                              `json:"status"`
	Options     []Option                                            `json:"-"`
	Unavailable string                                              `json:"-"`
	Run         func(ctx context.Context, in Input) (Output, error) `json:"-"`
}

type Input struct {
	Args     []string
	Flags    map[string]string
	Stdin    io.Reader
	defaults map[string]string
}

type Output struct {
	Stdout      string         `json:"stdout,omitempty"`
	ContentType string         `json:"content_type,omitempty"`
	Meta        map[string]any `json:"meta,omitempty"`
}

type Info struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Category    string   `json:"category"`
	Categories  []string `json:"categories,omitempty"`
	Description string   `json:"description"`
	Status      Status   `json:"status"`
}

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
