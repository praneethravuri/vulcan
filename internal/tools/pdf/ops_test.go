package pdf_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/praneethravuri/vulcan/internal/registry"
)

func TestWavePDFMutators(t *testing.T) {
	reg := newPDFReg(t)
	dir := t.TempDir()
	src := filepath.Join(dir, "src.pdf")
	writeSamplePDF(t, src, "WavePin")
	two := filepath.Join(dir, "two.pdf")
	writeSamplePDF(t, filepath.Join(dir, "a.pdf"), "A")
	writeSamplePDF(t, filepath.Join(dir, "b.pdf"), "B")
	if err := api.MergeCreateFile(context.Background(), []string{filepath.Join(dir, "a.pdf"), filepath.Join(dir, "b.pdf")}, two, false, nil); err != nil {
		t.Fatal(err)
	}

	t.Run("rotate-base64", func(t *testing.T) {
		tool, _ := reg.Get("pdf-rotate")
		out, err := tool.Run(context.Background(), registry.Input{
			Flags: map[string]string{"in": src, "angle": "90"},
		})
		if err != nil {
			t.Fatal(err)
		}
		if out.Meta["angle"] != "90" || out.Meta["encoding"] != "base64" {
			t.Fatalf("meta=%v", out.Meta)
		}
		raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(out.Stdout))
		if err != nil || !bytes.HasPrefix(raw, []byte("%PDF-")) {
			t.Fatalf("decoded header err=%v", err)
		}
	})

	t.Run("rotate-out-file", func(t *testing.T) {
		dest := filepath.Join(dir, "rotated.pdf")
		tool, _ := reg.Get("pdf-rotate")
		out, err := tool.Run(context.Background(), registry.Input{
			Flags: map[string]string{"in": src, "out": dest, "angle": "180"},
		})
		if err != nil {
			t.Fatal(err)
		}
		if out.Meta["path"] != dest || out.Meta["angle"] != "180" {
			t.Fatalf("meta=%v", out.Meta)
		}
		raw, err := os.ReadFile(dest)
		if err != nil || !bytes.HasPrefix(raw, []byte("%PDF-")) {
			t.Fatalf("out file err=%v", err)
		}
	})

	t.Run("reverse", func(t *testing.T) {
		tool, _ := reg.Get("pdf-reverse")
		out, err := tool.Run(context.Background(), registry.Input{Flags: map[string]string{"in": two}})
		if err != nil {
			t.Fatal(err)
		}
		if out.Meta["pages"] != 2 {
			t.Fatalf("meta=%v", out.Meta)
		}
	})

	t.Run("duplicate", func(t *testing.T) {
		tool, _ := reg.Get("pdf-duplicate")
		out, err := tool.Run(context.Background(), registry.Input{Args: []string{src}})
		if err != nil {
			t.Fatal(err)
		}
		if out.Meta["copied"] != true {
			t.Fatalf("meta=%v", out.Meta)
		}
	})

	t.Run("extract", func(t *testing.T) {
		tool, _ := reg.Get("pdf-extract")
		out, err := tool.Run(context.Background(), registry.Input{
			Flags: map[string]string{"in": two, "pages": "2"},
		})
		if err != nil {
			t.Fatal(err)
		}
		if out.Meta["pages"] != "2" {
			t.Fatalf("meta=%v", out.Meta)
		}
		raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(out.Stdout))
		if err != nil {
			t.Fatal(err)
		}
		tmp := filepath.Join(dir, "extracted.pdf")
		if err := os.WriteFile(tmp, raw, 0o644); err != nil {
			t.Fatal(err)
		}
		n, err := api.PageCountFile(context.Background(), tmp)
		if err != nil || n != 1 {
			t.Fatalf("pages=%d err=%v", n, err)
		}
	})

	t.Run("extract-odd", func(t *testing.T) {
		tool, _ := reg.Get("pdf-extract-odd-even")
		out, err := tool.Run(context.Background(), registry.Input{
			Flags: map[string]string{"in": two, "which": "odd"},
		})
		if err != nil {
			t.Fatal(err)
		}
		if out.Meta["which"] != "odd" {
			t.Fatalf("meta=%v", out.Meta)
		}
	})

	t.Run("delete-pages", func(t *testing.T) {
		tool, _ := reg.Get("pdf-delete-pages")
		out, err := tool.Run(context.Background(), registry.Input{
			Flags: map[string]string{"in": two, "pages": "1"},
		})
		if err != nil {
			t.Fatal(err)
		}
		if out.Meta["removed"] != "1" {
			t.Fatalf("meta=%v", out.Meta)
		}
	})

	t.Run("reorder", func(t *testing.T) {
		tool, _ := reg.Get("pdf-reorder")
		out, err := tool.Run(context.Background(), registry.Input{
			Flags: map[string]string{"in": two, "order": "2,1"},
		})
		if err != nil {
			t.Fatal(err)
		}
		if out.Meta["order"] != "2,1" {
			t.Fatalf("meta=%v", out.Meta)
		}
	})

	t.Run("reorder-requires-order", func(t *testing.T) {
		tool, _ := reg.Get("pdf-reorder")
		_, err := tool.Run(context.Background(), registry.Input{Flags: map[string]string{"in": two}})
		if err == nil || !strings.Contains(err.Error(), "--order") {
			t.Fatalf("error=%v", err)
		}
	})

	t.Run("inspector", func(t *testing.T) {
		tool, _ := reg.Get("pdf-inspector")
		out, err := tool.Run(context.Background(), registry.Input{Flags: map[string]string{"in": two}})
		if err != nil {
			t.Fatal(err)
		}
		if out.Meta["pages"] != 2 {
			t.Fatalf("meta=%v", out.Meta)
		}
		if !strings.Contains(out.Stdout, "pages=2\n") || !strings.Contains(out.Stdout, "bytes=") {
			t.Fatalf("stdout=%q", out.Stdout)
		}
	})

	t.Run("page-dimensions", func(t *testing.T) {
		tool, _ := reg.Get("pdf-page-dimensions")
		out, err := tool.Run(context.Background(), registry.Input{Flags: map[string]string{"in": src}})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.Stdout, "page=1 width=") {
			t.Fatalf("stdout=%q", out.Stdout)
		}
	})

	t.Run("watermark", func(t *testing.T) {
		tool, _ := reg.Get("pdf-watermark")
		out, err := tool.Run(context.Background(), registry.Input{
			Flags: map[string]string{"in": src, "text": "PIN"},
		})
		if err != nil {
			t.Fatal(err)
		}
		if out.Meta["watermark"] != "PIN" {
			t.Fatalf("meta=%v", out.Meta)
		}
	})

	t.Run("compare", func(t *testing.T) {
		tool, _ := reg.Get("pdf-compare")
		out, err := tool.Run(context.Background(), registry.Input{Args: []string{src, src}})
		if err != nil {
			t.Fatal(err)
		}
		if out.Stdout != "identical=true\n" {
			t.Fatalf("stdout=%q", out.Stdout)
		}
	})

	t.Run("compare-needs-two", func(t *testing.T) {
		tool, _ := reg.Get("pdf-compare")
		_, err := tool.Run(context.Background(), registry.Input{Args: []string{src}})
		if err == nil || !strings.Contains(err.Error(), "two pdf") {
			t.Fatalf("error=%v", err)
		}
	})

	t.Run("withIn-requires-in", func(t *testing.T) {
		tool, _ := reg.Get("pdf-rotate")
		_, err := tool.Run(context.Background(), registry.Input{})
		if err == nil || !strings.Contains(err.Error(), "--in is required") {
			t.Fatalf("error=%v", err)
		}
	})
}

func TestWavePDFProtectUnlock(t *testing.T) {
	reg := newPDFReg(t)
	dir := t.TempDir()
	src := filepath.Join(dir, "plain.pdf")
	writeSamplePDF(t, src, "PlainText")
	locked := filepath.Join(dir, "locked.pdf")
	pw := "pdf" + "-test-" + "lock"

	protect, _ := reg.Get("pdf-protect")
	out, err := protect.Run(context.Background(), registry.Input{
		Flags: map[string]string{"in": src, "out": locked, "password": pw},
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.Meta["encrypted"] != true || out.Meta["path"] != locked {
		t.Fatalf("meta=%v", out.Meta)
	}

	unlock, _ := reg.Get("pdf-unlock")
	unlocked := filepath.Join(dir, "unlocked.pdf")
	out, err = unlock.Run(context.Background(), registry.Input{
		Flags: map[string]string{"in": locked, "out": unlocked, "password": pw},
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.Meta["decrypted"] != true {
		t.Fatalf("meta=%v", out.Meta)
	}
	n, err := api.PageCountFile(context.Background(), unlocked)
	if err != nil || n != 1 {
		t.Fatalf("pages=%d err=%v", n, err)
	}
}

func TestWavePDFProtectRequiresPassword(t *testing.T) {
	reg := newPDFReg(t)
	src := filepath.Join(t.TempDir(), "plain.pdf")
	writeSamplePDF(t, src, "PlainText")
	tool, _ := reg.Get("pdf-protect")
	_, err := tool.Run(context.Background(), registry.Input{Flags: map[string]string{"in": src}})
	if err == nil || !strings.Contains(err.Error(), "--password") {
		t.Fatalf("error=%v", err)
	}
}
