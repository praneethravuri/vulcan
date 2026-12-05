package registry_test

import (
	"context"
	"strings"
	"testing"

	"github.com/praneethravuri/vulcan/internal/catalog"
	"github.com/praneethravuri/vulcan/internal/registry"
)

func TestUnavailableHiddenFromDefaultList(t *testing.T) {
	file := catalog.File{
		Schema: "vu.catalog.v1",
		Source: "test",
		Count:  1,
		Tools: []catalog.RawTool{{
			ID:          "demo-tool",
			Name:        "Demo",
			Description: "synthetic",
			Category:    "data",
			Categories:  []string{"data"},
		}},
	}
	reg := registry.New(file)
	if err := reg.RegisterUnavailable("demo-tool", "demo is unavailable until verified"); err != nil {
		t.Fatal(err)
	}
	for _, item := range reg.List(registry.ListOptions{}) {
		if item.ID == "demo-tool" {
			t.Fatalf("unavailable tool visible in default list")
		}
	}
	found := false
	for _, item := range reg.List(registry.ListOptions{Status: registry.StatusUnavailable}) {
		if item.ID == "demo-tool" {
			found = true
			if item.Status != registry.StatusUnavailable {
				t.Fatalf("status=%s", item.Status)
			}
		}
	}
	if !found {
		t.Fatal("unavailable filter missing demo-tool")
	}
	tool, ok := reg.Get("demo-tool")
	if !ok || tool.Run == nil {
		t.Fatal("demo-tool missing run")
	}
	_, err := tool.Run(context.Background(), registry.Input{})
	if err == nil || !strings.Contains(err.Error(), "unavailable") {
		t.Fatalf("run err=%v", err)
	}
}
