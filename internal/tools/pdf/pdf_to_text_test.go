package pdf_test

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/praneethravuri/vulcan/internal/registry"
)

func TestPDFTextToolsExtractPageText(t *testing.T) {
	requirePDFToText(t)
	reg := newPDFReg(t)
	data := makePDFWithTextAndComment()
	path := filepath.Join(t.TempDir(), "text.pdf")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		id   string
		in   registry.Input
		want string
		meta map[string]any
	}{
		{"pdf-to-text", registry.Input{Stdin: bytes.NewReader(data)}, "café\n<ok>&copy;\n\nSecond page\n", map[string]any{"pages": 3}},
		{"pdf-to-html", registry.Input{Args: []string{path}}, "<pre>café\n&lt;ok&gt;&amp;copy;\n\nSecond page\n</pre>\n", nil},
		{"pdf-word-counter", registry.Input{Flags: map[string]string{"in": path}}, "words=4\n", map[string]any{"words": 4}},
	} {
		t.Run(tc.id, func(t *testing.T) {
			tool, _ := reg.Get(tc.id)
			out, err := tool.Run(context.Background(), tc.in)
			if err != nil {
				t.Fatal(err)
			}
			if out.Stdout != tc.want {
				t.Errorf("stdout=%q, want %q", out.Stdout, tc.want)
			}
			for name, want := range tc.meta {
				if out.Meta[name] != want {
					t.Errorf("meta[%s]=%v, want %v", name, out.Meta[name], want)
				}
			}
		})
	}
}

func TestPDFToTextMissingDependency(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	tool, _ := newPDFReg(t).Get("pdf-to-text")
	_, err := tool.Run(context.Background(), registry.Input{Stdin: bytes.NewReader(makePDFWithTextAndComment())})
	if err == nil || !strings.Contains(err.Error(), "pdftotext") || !strings.Contains(err.Error(), "Poppler") {
		t.Fatalf("error=%v, want pdftotext dependency error", err)
	}
}

func requirePDFToText(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("requires Poppler's pdftotext")
	}
}

func makePDFWithTextAndComment() []byte {
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R 4 0 R 5 0 R] /Count 3 /MediaBox [0 0 612 792] /Resources << /Font << /F1 6 0 R >> >> >>",
		"<< /Type /Page /Parent 2 0 R /Contents 7 0 R >>",
		"<< /Type /Page /Parent 2 0 R >>",
		"<< /Type /Page /Parent 2 0 R /Contents 8 0 R >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>",
	}
	for _, stream := range []string{
		"% (A comment containing several words)\nBT /F1 14 Tf 36 720 Td [(caf) 0 <E9>] TJ 0 -20 Td (<ok>&copy;) Tj ET\n",
		"BT /F1 14 Tf 36 720 Td (Second page) Tj ET\n",
	} {
		objects = append(objects, fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", len(stream), stream))
	}

	var doc bytes.Buffer
	doc.WriteString("%PDF-1.4\n")
	offsets := make([]int, 0, len(objects))
	for i, object := range objects {
		offsets = append(offsets, doc.Len())
		fmt.Fprintf(&doc, "%d 0 obj\n%s\nendobj\n", i+1, object)
	}
	xref := doc.Len()
	fmt.Fprintf(&doc, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for _, offset := range offsets {
		fmt.Fprintf(&doc, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&doc, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xref)
	return doc.Bytes()
}
