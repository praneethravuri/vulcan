package pdf_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/praneethravuri/vulcan/internal/registry"
)

type pdfValidateView struct {
	Valid  bool `json:"valid"`
	Header struct {
		Present bool   `json:"present"`
		Version string `json:"version"`
	} `json:"header"`
	PageTree struct {
		OK    bool `json:"ok"`
		Pages int  `json:"pages"`
	} `json:"page_tree"`
	Parse struct {
		OK bool `json:"ok"`
	} `json:"parse"`
	Warnings []struct {
		Kind    string `json:"kind"`
		Message string `json:"message"`
	} `json:"warnings"`
}

func TestPDFValidateGoodFile(t *testing.T) {
	reg := newPDFReg(t)
	tool, ok := reg.Get("pdf-validate")
	if !ok {
		t.Fatal("missing pdf-validate")
	}
	if tool.Status != registry.StatusImplemented || tool.Run == nil {
		t.Fatalf("status=%s run_nil=%v", tool.Status, tool.Run == nil)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "ok.pdf")
	writeSamplePDF(t, path, "ValidateMe")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	headerLine := string(raw)
	if i := strings.IndexByte(headerLine, '\n'); i >= 0 {
		headerLine = headerLine[:i]
	}
	out, err := tool.Run(context.Background(), registry.Input{
		Flags: map[string]string{"in": path},
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.ContentType != "application/json" {
		t.Fatalf("content_type=%q", out.ContentType)
	}
	view := decodeValidate(t, out.Stdout)
	if !view.Valid || !view.Header.Present || !view.Parse.OK || !view.PageTree.OK {
		t.Fatalf("view=%+v", view)
	}
	if view.PageTree.Pages != 1 {
		t.Fatalf("pages=%d", view.PageTree.Pages)
	}
	if view.Header.Version == "" || !strings.HasPrefix(headerLine, "%PDF-"+view.Header.Version) {
		t.Fatalf("header=%q version=%q", headerLine, view.Header.Version)
	}
	if view.Warnings == nil {
		t.Fatal("warnings must be an array")
	}
}

func TestPDFValidateRejectsGarbageAndTruncation(t *testing.T) {
	reg := newPDFReg(t)
	tool, ok := reg.Get("pdf-validate")
	if !ok || tool.Run == nil {
		t.Fatal("pdf-validate is not runnable")
	}
	dir := t.TempDir()
	garbage := filepath.Join(dir, "nope.pdf")
	if err := os.WriteFile(garbage, []byte("not a pdf\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := tool.Run(context.Background(), registry.Input{Flags: map[string]string{"in": garbage}})
	if err == nil || !strings.Contains(err.Error(), "pdf validation failed") {
		t.Fatalf("want validation failure, err=%v", err)
	}
	view := decodeValidate(t, out.Stdout)
	if view.Valid || view.Header.Present || view.Parse.OK || view.PageTree.OK {
		t.Fatalf("garbage view=%+v", view)
	}
	if !hasWarningKind(view, "header") || !hasWarningKind(view, "parse") {
		t.Fatalf("warnings=%+v", view.Warnings)
	}
	if out.Meta["valid"] != false {
		t.Fatalf("meta=%v", out.Meta)
	}

	truncated := filepath.Join(dir, "cut.pdf")
	if err := os.WriteFile(truncated, []byte("%PDF-1.4\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err = tool.Run(context.Background(), registry.Input{Flags: map[string]string{"in": truncated}})
	if err == nil || !strings.Contains(err.Error(), "pdf validation failed") {
		t.Fatalf("want validation failure, err=%v", err)
	}
	view = decodeValidate(t, out.Stdout)
	if view.Valid || !view.Header.Present || view.Header.Version != "1.4" || view.Parse.OK {
		t.Fatalf("truncated view=%+v", view)
	}
	if len(view.Warnings) == 0 {
		t.Fatal("expected warnings")
	}
}

func TestPDFValidateRequiresInput(t *testing.T) {
	reg := newPDFReg(t)
	tool, _ := reg.Get("pdf-validate")
	_, err := tool.Run(context.Background(), registry.Input{})
	if err == nil || !strings.Contains(err.Error(), "--in") {
		t.Fatalf("err=%v", err)
	}
}

func decodeValidate(t *testing.T, stdout string) pdfValidateView {
	t.Helper()
	var view pdfValidateView
	if err := json.Unmarshal([]byte(stdout), &view); err != nil {
		t.Fatalf("json: %v stdout=%s", err, stdout)
	}
	return view
}

func hasWarningKind(view pdfValidateView, kind string) bool {
	for _, w := range view.Warnings {
		if w.Kind == kind && w.Message != "" {
			return true
		}
	}
	return false
}
