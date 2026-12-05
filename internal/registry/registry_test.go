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
	for _, item := range reg.List(registry.ListOptions{}) {
		if item.Status == registry.StatusUnavailable {
			t.Fatalf("unavailable %s visible in default list", item.ID)
		}
	}
	hidden := reg.List(registry.ListOptions{Status: registry.StatusUnavailable})
	if len(hidden) < 1 {
		t.Fatal("expected unavailable tools after RegisterAll")
	}
}
