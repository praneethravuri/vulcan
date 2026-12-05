package text_test

import (
	"context"
	"strings"
	"testing"

	"github.com/praneethravuri/vulcan/internal/catalog"
	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/tools/text"
)

func TestTextDiffUnified(t *testing.T) {
	tool := mustTextTool(t, "text-diff")
	out, err := tool.Run(context.Background(), registry.Input{
		Args: []string{"line1\nline2\n", "line1\nlineX\n"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.Stdout, "-line2") || !strings.Contains(out.Stdout, "+lineX") {
		t.Fatalf("stdout=%q", out.Stdout)
	}
}

func TestMarkdownToHTMLBasic(t *testing.T) {
	tool := mustTextTool(t, "markdown-to-html")
	out, err := tool.Run(context.Background(), registry.Input{
		Args: []string{"# Title\n\nHello **world**"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.Stdout, "<h1>") || !strings.Contains(out.Stdout, "<strong>") {
		t.Fatalf("stdout=%q", out.Stdout)
	}
}

func mustTextTool(t *testing.T, id string) *registry.Tool {
	t.Helper()
	file, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	reg := registry.New(file)
	text.Register(reg)
	tool, ok := reg.Get(id)
	if !ok || tool.Run == nil {
		t.Fatalf("missing %s", id)
	}
	return tool
}
