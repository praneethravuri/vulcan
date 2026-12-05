package registry_test

import (
	"context"
	"strings"
	"testing"

	"github.com/praneethravuri/vulcan/internal/catalog"
	"github.com/praneethravuri/vulcan/internal/registry"
)

func TestUnavailableHiddenFromDefaultList(t *testing.T) {
	file, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	reg := registry.New(file)
	if err := reg.RegisterUnavailable("pdf-redact", "pdf redaction is unavailable until verified"); err != nil {
		t.Fatal(err)
	}
	for _, item := range reg.List(registry.ListOptions{}) {
		if item.ID == "pdf-redact" {
			t.Fatalf("unavailable tool visible in default list")
		}
	}
	found := false
	for _, item := range reg.List(registry.ListOptions{Status: registry.StatusUnavailable}) {
		if item.ID == "pdf-redact" {
			found = true
			if item.Status != registry.StatusUnavailable {
				t.Fatalf("status=%s", item.Status)
			}
		}
	}
	if !found {
		t.Fatal("unavailable filter missing pdf-redact")
	}
	tool, ok := reg.Get("pdf-redact")
	if !ok || tool.Run == nil {
		t.Fatal("pdf-redact missing run")
	}
	_, err = tool.Run(context.Background(), registry.Input{})
	if err == nil || !strings.Contains(err.Error(), "unavailable") {
		t.Fatalf("run err=%v", err)
	}
}
