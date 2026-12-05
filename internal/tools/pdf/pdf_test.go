package pdf_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/praneethravuri/vulcan/internal/catalog"
	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/tools/pdf"
)

func TestRegisterWave3PDFTools(t *testing.T) {
	reg := registry.New(mustCatalog(t))
	pdf.Register(reg)
	ids := []string{
		"pdf-merge",
		"pdf-split",
		"pdf-page-counter",
		"pdf-to-text",
		"text-to-pdf",
		"images-to-pdf",
	}
	for _, id := range ids {
		tool, ok := reg.Get(id)
		if !ok {
			t.Fatalf("missing catalog id %s", id)
		}
		if tool.Status != registry.StatusImplemented || tool.Run == nil {
			t.Fatalf("%s status=%s run_nil=%v", id, tool.Status, tool.Run == nil)
		}
	}
}

func TestTextToPDFJapaneseExtractable(t *testing.T) {
	reg := newPDFReg(t)
	tool, _ := reg.Get("text-to-pdf")
	out, err := tool.Run(context.Background(), registry.Input{
		Args: []string{"日本語の文"},
	})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(out.Stdout))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(raw, []byte("%PDF-")) {
		t.Fatalf("not pdf")
	}
	if out.Meta["font"] == "Helvetica" || out.Meta["font"] == "" {
		t.Fatalf("expected embedded unicode font, meta=%v", out.Meta)
	}
	dir := t.TempDir()
	pdfPath := filepath.Join(dir, "jp.pdf")
	if err := os.WriteFile(pdfPath, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := exec.LookPath("pdftotext"); err == nil {
		outTxt := filepath.Join(dir, "jp.txt")
		cmd := exec.Command("pdftotext", "-enc", "UTF-8", pdfPath, outTxt)
		if err := cmd.Run(); err != nil {
			t.Fatalf("pdftotext: %v", err)
		}
		got, err := os.ReadFile(outTxt)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(got), "日本語") {
			t.Fatalf("extracted=%q", got)
		}
	}
}

func TestTextToPDFAndPageCounter(t *testing.T) {
	reg := newPDFReg(t)
	dir := t.TempDir()
	outPath := filepath.Join(dir, "hello.pdf")
	textTool, _ := reg.Get("text-to-pdf")
	out, err := textTool.Run(context.Background(), registry.Input{
		Args:  []string{"Hello Vulcan Wave3"},
		Flags: map[string]string{"out": outPath},
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.Meta["path"] != outPath {
		t.Fatalf("meta=%v", out.Meta)
	}
	raw, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(raw, []byte("%PDF-")) {
		t.Fatalf("not a pdf: %q", raw[:min(8, len(raw))])
	}
	counter, _ := reg.Get("pdf-page-counter")
	countOut, err := counter.Run(context.Background(), registry.Input{
		Flags: map[string]string{"in": outPath},
	})
	if err != nil {
		t.Fatal(err)
	}
	if countOut.Meta["pages"] != 1 {
		t.Fatalf("meta=%v", countOut.Meta)
	}
	if !strings.Contains(countOut.Stdout, "pages: 1") {
		t.Fatalf("stdout=%q", countOut.Stdout)
	}
}

func TestPDFMerge(t *testing.T) {
	reg := newPDFReg(t)
	dir := t.TempDir()
	a := filepath.Join(dir, "a.pdf")
	b := filepath.Join(dir, "b.pdf")
	writeSamplePDF(t, a, "Page A")
	writeSamplePDF(t, b, "Page B")
	outPath := filepath.Join(dir, "merged.pdf")
	tool, _ := reg.Get("pdf-merge")
	out, err := tool.Run(context.Background(), registry.Input{
		Args:  []string{a, b},
		Flags: map[string]string{"out": outPath},
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.Meta["path"] != outPath {
		t.Fatalf("meta=%v", out.Meta)
	}
	n, err := api.PageCountFile(context.Background(), outPath)
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("pages=%d", n)
	}
}

func TestPDFSplit(t *testing.T) {
	reg := newPDFReg(t)
	dir := t.TempDir()
	a := filepath.Join(dir, "a.pdf")
	b := filepath.Join(dir, "b.pdf")
	merged := filepath.Join(dir, "merged.pdf")
	writeSamplePDF(t, a, "One")
	writeSamplePDF(t, b, "Two")
	if err := api.MergeCreateFile(context.Background(), []string{a, b}, merged, false, nil); err != nil {
		t.Fatal(err)
	}
	outDir := filepath.Join(dir, "spans")
	tool, _ := reg.Get("pdf-split")
	out, err := tool.Run(context.Background(), registry.Input{
		Flags: map[string]string{"in": merged, "out": outDir, "span": "1"},
	})
	if err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(outDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) < 2 {
		t.Fatalf("expected >=2 split files, got %d meta=%v", len(entries), out.Meta)
	}
}

func TestPDFToText(t *testing.T) {
	reg := newPDFReg(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "t.pdf")
	writeSamplePDF(t, path, "ExtractMePlease")
	tool, _ := reg.Get("pdf-to-text")
	out, err := tool.Run(context.Background(), registry.Input{
		Flags: map[string]string{"in": path},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.Stdout, "ExtractMePlease") {
		t.Fatalf("stdout=%q", out.Stdout)
	}
}

func TestImagesToPDF(t *testing.T) {
	reg := newPDFReg(t)
	dir := t.TempDir()
	imgPath := filepath.Join(dir, "tiny.png")
	if err := os.WriteFile(imgPath, tinyPNG(t, 4, 4), 0o644); err != nil {
		t.Fatal(err)
	}
	outPath := filepath.Join(dir, "from-img.pdf")
	tool, _ := reg.Get("images-to-pdf")
	out, err := tool.Run(context.Background(), registry.Input{
		Args:  []string{imgPath},
		Flags: map[string]string{"out": outPath},
	})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(raw, []byte("%PDF-")) {
		t.Fatalf("not pdf meta=%v", out.Meta)
	}
	n, err := api.PageCountFile(context.Background(), outPath)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("pages=%d", n)
	}
}

func TestPDFMergeBase64(t *testing.T) {
	reg := newPDFReg(t)
	dir := t.TempDir()
	a := filepath.Join(dir, "a.pdf")
	writeSamplePDF(t, a, "Solo")
	tool, _ := reg.Get("pdf-merge")
	out, err := tool.Run(context.Background(), registry.Input{
		Args: []string{a},
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.Meta["encoding"] != "base64" {
		t.Fatalf("meta=%v", out.Meta)
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(out.Stdout))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(raw, []byte("%PDF-")) {
		t.Fatalf("decoded header %q", raw[:min(8, len(raw))])
	}
}

func TestPDFMergeRequiresInputs(t *testing.T) {
	reg := newPDFReg(t)
	tool, _ := reg.Get("pdf-merge")
	_, err := tool.Run(context.Background(), registry.Input{})
	if err == nil {
		t.Fatal("expected error")
	}
}

func newPDFReg(t *testing.T) *registry.Registry {
	t.Helper()
	reg := registry.New(mustCatalog(t))
	pdf.Register(reg)
	return reg
}

func mustCatalog(t *testing.T) catalog.File {
	t.Helper()
	file, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	return file
}

func writeSamplePDF(t *testing.T, path, text string) {
	t.Helper()
	escaped := strings.ReplaceAll(text, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `"`, `\"`)
	jsonDoc := `{"paper":"A4","pages":{"1":{"content":{"text":[{"value":"` + escaped + `","anchor":"tl","dx":40,"dy":-40,"width":500,"font":{"name":"Helvetica","size":14}}]}}}}`
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	conf := model.NewDefaultConfiguration()
	if err := api.Create(context.Background(), nil, strings.NewReader(jsonDoc), f, conf); err != nil {
		t.Fatal(err)
	}
}

func tinyPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: 200, G: 10, B: 10, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
