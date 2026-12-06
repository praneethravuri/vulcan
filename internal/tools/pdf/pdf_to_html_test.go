package pdf_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/praneethravuri/vulcan/internal/registry"
)

func TestPDFToHTMLNoOperatorLeak(t *testing.T) {
	requirePDFToText(t)
	reg := newPDFReg(t)
	dir := t.TempDir()
	pdfPath := filepath.Join(dir, "doc.pdf")
	textTool, _ := reg.Get("text-to-pdf")
	_, err := textTool.Run(context.Background(), registry.Input{
		Args:  []string{"Hello World\nPage two text"},
		Flags: map[string]string{"out": pdfPath},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(pdfPath); err != nil {
		t.Fatal(err)
	}
	tool, _ := reg.Get("pdf-to-html")
	out, err := tool.Run(context.Background(), registry.Input{
		Flags: map[string]string{"in": pdfPath},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, op := range []string{" Tj", " ET", " BT", " Td", " Tw", " RG", " rg"} {
		if strings.Contains(out.Stdout, op) {
			t.Fatalf("PDF operator %q leaked into HTML: %q", strings.TrimSpace(op), out.Stdout)
		}
	}
	if !strings.Contains(out.Stdout, "Hello World") {
		t.Fatalf("missing text: %q", out.Stdout)
	}
	if !strings.Contains(out.Stdout, "Page two text") {
		t.Fatalf("missing text: %q", out.Stdout)
	}
}
