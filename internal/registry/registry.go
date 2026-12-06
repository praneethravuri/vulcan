package registry

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/praneethravuri/vulcan/internal/catalog"
)

type Registry struct {
	mu    sync.RWMutex
	byID  map[string]*Tool
	order []string
}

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

func (r *Registry) Register(id string, run func(ctx context.Context, in Input) (Output, error), options ...Option) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.byID[id]
	if !ok {
		return fmt.Errorf("unknown tool id %q", id)
	}
	t.Options = append([]Option(nil), options...)
	t.Run = run
	if len(options) != 0 && run != nil {
		defaults := make(map[string]string, len(options))
		for _, option := range options {
			if option.Default != nil {
				defaults[option.Name] = fmt.Sprint(option.Default)
			}
		}
		t.Run = func(ctx context.Context, in Input) (Output, error) {
			in.defaults = defaults
			return run(ctx, in)
		}
	}
	t.Status = StatusImplemented
	return nil
}

func (r *Registry) MustRegister(id string, run func(ctx context.Context, in Input) (Output, error), options ...Option) {
	if err := r.Register(id, run, options...); err != nil {
		panic(err)
	}
}

func (r *Registry) RegisterUnavailable(id, reason string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.byID[id]
	if !ok {
		return fmt.Errorf("unknown tool id %q", id)
	}
	msg := strings.TrimSpace(reason)
	if msg == "" {
		msg = "tool is unavailable"
	}
	t.Status = StatusUnavailable
	t.Unavailable = msg
	t.Run = func(ctx context.Context, in Input) (Output, error) {
		return Output{}, fmt.Errorf("unavailable: %s", msg)
	}
	return nil
}

func (r *Registry) MustRegisterUnavailable(id, reason string) {
	if err := r.RegisterUnavailable(id, reason); err != nil {
		panic(err)
	}
}

func (r *Registry) Get(id string) (*Tool, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	t, ok := r.byID[id]
	return t, ok
}

type ListOptions struct {
	Category string
	Status   Status
}

func (r *Registry) List(opts ListOptions) []Info {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Info, 0, len(r.order))
	for _, id := range r.order {
		t := r.byID[id]
		if opts.Category != "" && !hasCategory(t, opts.Category) {
			continue
		}
		if opts.Status != "" {
			if t.Status != opts.Status {
				continue
			}
		} else if t.Status == StatusUnavailable {
			continue
		}
		out = append(out, t.Info())
	}
	return out
}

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
		if t.Status == StatusUnavailable {
			continue
		}
		hay := strings.ToLower(strings.Join([]string{
			t.ID, t.Name, t.Description, t.Category, strings.Join(t.Categories, " "),
		}, " "))
		if strings.Contains(hay, q) {
			out = append(out, t.Info())
		}
	}
	return out
}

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

func (r *Registry) IDs() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]string, len(r.order))
	copy(out, r.order)
	return out
}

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
