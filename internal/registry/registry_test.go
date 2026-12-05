package registry_test

import (
	"testing"

	"github.com/praneethravuri/agent-tools/internal/catalog"
	"github.com/praneethravuri/agent-tools/internal/registry"
	"github.com/praneethravuri/agent-tools/internal/tools"
)

func TestCatalogCount(t *testing.T) {
	file, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	if file.Count != 547 {
		t.Fatalf("count=%d want 547", file.Count)
	}
	reg := registry.New(file)
	tools.RegisterAll(reg)
	total, implemented := reg.Count()
	if total != 547 {
		t.Fatalf("total=%d want 547", total)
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
	if len(items) != 547 {
		t.Fatalf("list len=%d", len(items))
	}
	if items[0].ID == "" || items[0].Name == "" || items[0].Category == "" || items[0].Description == "" {
		t.Fatalf("incomplete info: %+v", items[0])
	}
	if items[0].Status != registry.StatusStub && items[0].Status != registry.StatusImplemented {
		t.Fatalf("bad status %q", items[0].Status)
	}
}
