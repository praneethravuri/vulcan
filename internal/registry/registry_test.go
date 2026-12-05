package registry_test

import (
	"testing"

	"github.com/praneethravuri/vulcan/internal/catalog"
	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/tools"
)

func TestCatalogCount(t *testing.T) {
	file, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	if file.Count < 1 {
		t.Fatal("empty catalog")
	}
	reg := registry.New(file)
	tools.RegisterAll(reg)
	total, implemented := reg.Count()
	if total != file.Count {
		t.Fatalf("total=%d want %d", total, file.Count)
	}
	if implemented < 5 {
		t.Fatalf("implemented=%d", implemented)
	}
	for _, id := range []string{
		"json-formatter",
		"hash-generator",
		"password-generator",
	} {
		tool, ok := reg.Get(id)
		if !ok {
			t.Fatalf("missing %s", id)
		}
		if tool.Status != registry.StatusImplemented {
			t.Fatalf("%s status=%s want implemented", id, tool.Status)
		}
	}
}

func TestListJSONShape(t *testing.T) {
	file, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	reg := registry.New(file)
	items := reg.List(registry.ListOptions{})
	if len(items) != file.Count {
		t.Fatalf("list len=%d before register want %d", len(items), file.Count)
	}
	if items[0].ID == "" || items[0].Name == "" || items[0].Category == "" || items[0].Description == "" {
		t.Fatalf("incomplete info: %+v", items[0])
	}
	tools.RegisterAll(reg)
	listed := reg.List(registry.ListOptions{})
	if len(listed) != file.Count {
		t.Fatalf("list len=%d want %d (catalog should be working tools only)", len(listed), file.Count)
	}
	for _, item := range listed {
		if item.Status != registry.StatusImplemented {
			t.Fatalf("%s status=%s want implemented", item.ID, item.Status)
		}
	}
	if hidden := reg.List(registry.ListOptions{Status: registry.StatusUnavailable}); len(hidden) != 0 {
		t.Fatalf("unexpected unavailable tools: %d", len(hidden))
	}
	if stubs := reg.List(registry.ListOptions{Status: registry.StatusStub}); len(stubs) != 0 {
		t.Fatalf("unexpected stub tools: %d", len(stubs))
	}
	total, implemented := reg.Count()
	if total != implemented || total != file.Count {
		t.Fatalf("total=%d implemented=%d catalog=%d", total, implemented, file.Count)
	}
}
