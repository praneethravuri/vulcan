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
	if file.Count != 539 {
		t.Fatalf("count=%d want 539", file.Count)
	}
	reg := registry.New(file)
	tools.RegisterAll(reg)
	total, implemented := reg.Count()
	if total != 539 {
		t.Fatalf("total=%d want 539", total)
	}
	if implemented < 5 {
		t.Fatalf("implemented=%d want at least one per wave-1 category", implemented)
	}
	for _, id := range []string{
		"character-counter",
		"json-formatter",
		"hash-generator",
		"bytes-converter",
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
	if len(items) != 539 {
		t.Fatalf("list len=%d before register", len(items))
	}
	if items[0].ID == "" || items[0].Name == "" || items[0].Category == "" || items[0].Description == "" {
		t.Fatalf("incomplete info: %+v", items[0])
	}
	tools.RegisterAll(reg)
	for _, item := range reg.List(registry.ListOptions{}) {
		if item.Status == registry.StatusUnavailable {
			t.Fatalf("unavailable %s visible in default list", item.ID)
		}
	}
	hidden := reg.List(registry.ListOptions{Status: registry.StatusUnavailable})
	if len(hidden) < 8 {
		t.Fatalf("unavailable count=%d", len(hidden))
	}
}
