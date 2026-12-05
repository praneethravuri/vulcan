package registry

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/praneethravuri/agent-tools/internal/catalog"
)

// Registry is the single source of truth for tool metadata and runners.
type Registry struct {
	mu    sync.RWMutex
	byID  map[string]*Tool
	order []string
}

// New builds a registry from the embedded catalog. All tools start as stubs.
func New(file catalog.File) *Registry {
	r := &Registry{
		byID:  make(map[string]*Tool, len(file.Tools)),
		order: make([]string, 0, len(file.Tools)),
	}
	for _, raw := range file.Tools {
		cats := append([]string(nil), raw.Categories...)
		t := &Tool{
			ID:          raw.ID,
			Name:        raw.Name,
			Category:    raw.Category,
			Categories:  cats,
			Description: raw.Description,
			Status:      StatusStub,
		}
		r.byID[t.ID] = t
		r.order = append(r.order, t.ID)
	}
	return r
}

// Register marks a tool implemented and attaches its Run function.
func (r *Registry) Register(id string, run func(ctx context.Context, in Input) (Output, error)) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.byID[id]
	if !ok {
		return fmt.Errorf("unknown tool id %q", id)
	}
	t.Run = run
	t.Status = StatusImplemented
	return nil
}

// MustRegister panics if id is missing. Used by init wiring.
func (r *Registry) MustRegister(id string, run func(ctx context.Context, in Input) (Output, error)) {
	if err := r.Register(id, run); err != nil {
		panic(err)
	}
}

// Get returns a tool by id.
func (r *Registry) Get(id string) (*Tool, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	t, ok := r.byID[id]
	return t, ok
}

// ListOptions filters List results.
type ListOptions struct {
	Category string
	Status   Status
}

// List returns tools in catalog order, optionally filtered.
func (r *Registry) List(opts ListOptions) []Info {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Info, 0, len(r.order))
	for _, id := range r.order {
		t := r.byID[id]
		if opts.Category != "" && !hasCategory(t, opts.Category) {
			continue
		}
		if opts.Status != "" && t.Status != opts.Status {
			continue
		}
		out = append(out, t.Info())
	}
	return out
}

// Search returns tools whose id, name, description, or category match query.
func (r *Registry) Search(query string) []Info {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return nil
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Info, 0)
	for _, id := range r.order {
		t := r.byID[id]
		hay := strings.ToLower(strings.Join([]string{
			t.ID, t.Name, t.Description, t.Category, strings.Join(t.Categories, " "),
		}, " "))
		if strings.Contains(hay, q) {
			out = append(out, t.Info())
		}
	}
	return out
}

// Count returns total tools and how many are implemented.
func (r *Registry) Count() (total, implemented int) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	total = len(r.order)
	for _, id := range r.order {
		if r.byID[id].Status == StatusImplemented {
			implemented++
		}
	}
	return total, implemented
}

// IDs returns all tool ids in catalog order.
func (r *Registry) IDs() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]string, len(r.order))
	copy(out, r.order)
	return out
}

// ImplementedIDs returns sorted implemented tool ids (stable for tests).
func (r *Registry) ImplementedIDs() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []string
	for _, id := range r.order {
		if r.byID[id].Status == StatusImplemented {
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return out
}

func hasCategory(t *Tool, cat string) bool {
	cat = strings.ToLower(cat)
	if strings.EqualFold(t.Category, cat) {
		return true
	}
	for _, c := range t.Categories {
		if strings.EqualFold(c, cat) {
			return true
		}
	}
	return false
}
