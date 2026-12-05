package pdf_test

import (
	"context"
	"encoding/json"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/praneethravuri/vulcan/internal/registry"
)

type pdfRenderView struct {
	Renderer string   `json:"renderer"`
	DPI      int      `json:"dpi"`
	Format   string   `json:"format"`
	Pages    []int    `json:"pages"`
	Files    []string `json:"files"`
}

func TestPDFRenderRequiresExplicitRenderer(t *testing.T) {
	reg := newPDFReg(t)
	tool, ok := reg.Get("pdf-render")
	if !ok || tool.Status != registry.StatusImplemented || tool.Run == nil {
		t.Fatalf("pdf-render status=%s run_nil=%v", statusOf(tool, ok), ok && tool.Run == nil)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "page.pdf")
	writeSamplePDF(t, path, "RenderMe")
	outDir := filepath.Join(dir, "out")
	base := map[string]string{
		"in":       path,
		"renderer": "pdftoppm",
		"dpi":      "72",
		"format":   "png",
		"out":      outDir,
		"pages":    "1",
		"name":     "sheet",
	}
	cases := []struct {
		drop string
		want string
	}{
		{drop: "renderer", want: "--renderer"},
		{drop: "dpi", want: "--dpi"},
		{drop: "format", want: "--format"},
		{drop: "out", want: "--out"},
	}
	for _, tc := range cases {
		flags := copyFlags(base)
		delete(flags, tc.drop)
		_, err := tool.Run(context.Background(), registry.Input{Flags: flags})
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("drop %s err=%v", tc.drop, err)
		}
	}
	flags := copyFlags(base)
	flags["renderer"] = "no-such"
	_, err := tool.Run(context.Background(), registry.Input{Flags: flags})
	if err == nil || !strings.Contains(err.Error(), "unknown renderer") {
		t.Fatalf("unknown err=%v", err)
	}
	flags = copyFlags(base)
	flags["pages"] = "9"
	_, err = tool.Run(context.Background(), registry.Input{Flags: flags})
	if err == nil || !strings.Contains(err.Error(), "pages") {
		t.Fatalf("pages err=%v", err)
	}
	flags = copyFlags(base)
	flags["pages"] = "1-2"
	_, err = tool.Run(context.Background(), registry.Input{Flags: flags})
	if err == nil || !strings.Contains(err.Error(), "pages") {
		t.Fatalf("range err=%v", err)
	}
	flags = copyFlags(base)
	flags["dpi"] = "0"
	_, err = tool.Run(context.Background(), registry.Input{Flags: flags})
	if err == nil || !strings.Contains(err.Error(), "--dpi") {
		t.Fatalf("dpi err=%v", err)
	}
}

func TestPDFRenderFailsWhenRendererMissing(t *testing.T) {
	reg := newPDFReg(t)
	tool, ok := reg.Get("pdf-render")
	if !ok || tool.Run == nil {
		t.Fatal("pdf-render is not runnable")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "page.pdf")
	writeSamplePDF(t, path, "RenderMe")
	t.Setenv("PATH", dir)
	_, err := tool.Run(context.Background(), registry.Input{Flags: map[string]string{
		"in":       path,
		"renderer": "pdftoppm",
		"dpi":      "72",
		"format":   "png",
		"out":      filepath.Join(dir, "out"),
		"pages":    "1",
		"name":     "sheet",
	}})
	if err == nil || !strings.Contains(err.Error(), "pdftoppm not found") {
		t.Fatalf("err=%v", err)
	}
}

func TestPDFRenderNamesPagesAndHonorsDPI(t *testing.T) {
	if _, err := exec.LookPath("pdftoppm"); err != nil {
		t.Skip("pdftoppm is not installed")
	}
	reg := newPDFReg(t)
	tool, _ := reg.Get("pdf-render")
	dir := t.TempDir()
	path := filepath.Join(dir, "page.pdf")
	writeSamplePDF(t, path, "RenderMe")
	pngDir := filepath.Join(dir, "png")
	out, err := tool.Run(context.Background(), registry.Input{Flags: map[string]string{
		"in":       path,
		"renderer": "pdftoppm",
		"dpi":      "72",
		"format":   "png",
		"out":      pngDir,
		"pages":    "1",
		"name":     "sheet",
	}})
	if err != nil {
		t.Fatal(err)
	}
	view := decodeRender(t, out.Stdout)
	if view.Renderer != "pdftoppm" || view.DPI != 72 || view.Format != "png" || len(view.Pages) != 1 || view.Pages[0] != 1 {
		t.Fatalf("view=%+v", view)
	}
	want := filepath.Join(pngDir, "sheet-1.png")
	if len(view.Files) != 1 || view.Files[0] != want {
		t.Fatalf("files=%v", view.Files)
	}
	wide := imageSize(t, want)
	smallDir := filepath.Join(dir, "small")
	if _, err := tool.Run(context.Background(), registry.Input{Flags: map[string]string{
		"in":       path,
		"renderer": "pdftoppm",
		"dpi":      "36",
		"format":   "jpeg",
		"out":      smallDir,
		"name":     "sheet",
	}}); err != nil {
		t.Fatal(err)
	}
	jpg := filepath.Join(smallDir, "sheet-1.jpg")
	narrow := imageSize(t, jpg)
	if wide.x <= narrow.x || wide.y <= narrow.y {
		t.Fatalf("dpi sizes 72=%v 36=%v", wide, narrow)
	}
}

func decodeRender(t *testing.T, stdout string) pdfRenderView {
	t.Helper()
	var view pdfRenderView
	if err := json.Unmarshal([]byte(stdout), &view); err != nil {
		t.Fatalf("json: %v stdout=%s", err, stdout)
	}
	return view
}

func imageSize(t *testing.T, path string) struct{ x, y int } {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Width < 1 || cfg.Height < 1 {
		t.Fatalf("empty image %s", path)
	}
	return struct{ x, y int }{cfg.Width, cfg.Height}
}

func copyFlags(in map[string]string) map[string]string {
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func statusOf(tool *registry.Tool, ok bool) registry.Status {
	if !ok || tool == nil {
		return ""
	}
	return tool.Status
}
