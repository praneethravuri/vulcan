package files_test

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/praneethravuri/vulcan/internal/catalog"
	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/tools/files"
)

func TestRegisterWave3FileTools(t *testing.T) {
	reg := registry.New(mustCatalog(t))
	files.Register(reg)
	ids := []string{
		"zip-create",
		"zip-browser",
		"zip-tool",
		"file-hash",
		"file-compare",
		"file-type-detector",
		"mime-lookup",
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

func TestZipCreateAndBrowser(t *testing.T) {
	reg := newFilesReg(t)
	dir := t.TempDir()
	a := filepath.Join(dir, "a.txt")
	b := filepath.Join(dir, "b.txt")
	if err := os.WriteFile(a, []byte("alpha"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("bravo"), 0o644); err != nil {
		t.Fatal(err)
	}
	outZip := filepath.Join(dir, "out.zip")
	create, _ := reg.Get("zip-create")
	out, err := create.Run(context.Background(), registry.Input{
		Args:  []string{a, b},
		Flags: map[string]string{"out": outZip},
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.Meta["path"] != outZip {
		t.Fatalf("meta=%v", out.Meta)
	}
	raw, err := os.ReadFile(outZip)
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) < 4 || string(raw[:2]) != "PK" {
		t.Fatalf("not a zip: %q", raw[:min(8, len(raw))])
	}

	browser, _ := reg.Get("zip-browser")
	listed, err := browser.Run(context.Background(), registry.Input{
		Flags: map[string]string{"in": outZip},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(listed.Stdout, "a.txt") || !strings.Contains(listed.Stdout, "b.txt") {
		t.Fatalf("stdout=%q", listed.Stdout)
	}
	entries, ok := listed.Meta["entries"].([]map[string]any)
	if !ok {
		if arr, ok2 := listed.Meta["entries"].([]any); ok2 {
			if len(arr) != 2 {
				t.Fatalf("entries=%v", listed.Meta["entries"])
			}
		} else {
			t.Fatalf("entries meta missing: %v", listed.Meta)
		}
	} else if len(entries) != 2 {
		t.Fatalf("entries=%v", entries)
	}
}

func TestZipToolExtractSelected(t *testing.T) {
	reg := newFilesReg(t)
	dir := t.TempDir()
	src := filepath.Join(dir, "src.txt")
	other := filepath.Join(dir, "other.txt")
	if err := os.WriteFile(src, []byte("only-me"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(other, []byte("skip"), 0o644); err != nil {
		t.Fatal(err)
	}
	zipPath := filepath.Join(dir, "pack.zip")
	create, _ := reg.Get("zip-create")
	if _, err := create.Run(context.Background(), registry.Input{
		Args:  []string{src, other},
		Flags: map[string]string{"out": zipPath},
	}); err != nil {
		t.Fatal(err)
	}
	outDir := filepath.Join(dir, "extracted")
	tool, _ := reg.Get("zip-tool")
	out, err := tool.Run(context.Background(), registry.Input{
		Args:  []string{"src.txt"},
		Flags: map[string]string{"in": zipPath, "out": outDir},
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(outDir, "src.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "only-me" {
		t.Fatalf("got %q", got)
	}
	if _, err := os.Stat(filepath.Join(outDir, "other.txt")); !os.IsNotExist(err) {
		t.Fatalf("other.txt should not be extracted: %v", err)
	}
	if out.Meta["extracted"] == nil {
		t.Fatalf("meta=%v", out.Meta)
	}
}

func TestZipCreateRequiresInputs(t *testing.T) {
	reg := newFilesReg(t)
	tool, _ := reg.Get("zip-create")
	_, err := tool.Run(context.Background(), registry.Input{})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestFileHash(t *testing.T) {
	reg := newFilesReg(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "f.bin")
	payload := []byte("hash-me")
	if err := os.WriteFile(path, payload, 0o644); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(payload)
	want := hex.EncodeToString(sum[:])
	tool, _ := reg.Get("file-hash")
	out, err := tool.Run(context.Background(), registry.Input{
		Flags: map[string]string{"in": path, "algo": "sha256"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out.Stdout) != want {
		t.Fatalf("stdout=%q want=%q", out.Stdout, want)
	}
	if out.Meta["hex"] != want || out.Meta["algo"] != "sha256" {
		t.Fatalf("meta=%v", out.Meta)
	}
}

func TestFileCompare(t *testing.T) {
	reg := newFilesReg(t)
	dir := t.TempDir()
	a := filepath.Join(dir, "a")
	b := filepath.Join(dir, "b")
	c := filepath.Join(dir, "c")
	if err := os.WriteFile(a, []byte("same"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("same"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(c, []byte("diff"), 0o644); err != nil {
		t.Fatal(err)
	}
	tool, _ := reg.Get("file-compare")
	same, err := tool.Run(context.Background(), registry.Input{Args: []string{a, b}})
	if err != nil {
		t.Fatal(err)
	}
	if same.Meta["identical"] != true {
		t.Fatalf("meta=%v", same.Meta)
	}
	diff, err := tool.Run(context.Background(), registry.Input{Args: []string{a, c}})
	if err != nil {
		t.Fatal(err)
	}
	if diff.Meta["identical"] != false {
		t.Fatalf("meta=%v", diff.Meta)
	}
}

func TestFileTypeDetector(t *testing.T) {
	reg := newFilesReg(t)
	tool, _ := reg.Get("file-type-detector")
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("x.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte("x")); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	out, err := tool.Run(context.Background(), registry.Input{
		Stdin: bytes.NewReader(buf.Bytes()),
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.Meta["type"] != "zip" && out.Meta["mime"] != "application/zip" {
		t.Fatalf("meta=%v", out.Meta)
	}
}

func TestFileTypeDetectorJSONWithLeadingWhitespace(t *testing.T) {
	reg := newFilesReg(t)
	tool, _ := reg.Get("file-type-detector")
	out, err := tool.Run(context.Background(), registry.Input{
		Stdin: strings.NewReader("  \n\t{\"a\":1}"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.Meta["type"] != "json" {
		t.Fatalf("meta=%v", out.Meta)
	}
}

func TestMimeLookup(t *testing.T) {
	reg := newFilesReg(t)
	tool, _ := reg.Get("mime-lookup")
	out, err := tool.Run(context.Background(), registry.Input{Args: []string{".png"}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.Stdout, "image/png") {
		t.Fatalf("stdout=%q", out.Stdout)
	}
	rev, err := tool.Run(context.Background(), registry.Input{Args: []string{"image/jpeg"}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.ToLower(rev.Stdout), "jpg") && !strings.Contains(strings.ToLower(rev.Stdout), "jpeg") {
		t.Fatalf("stdout=%q", rev.Stdout)
	}
}

func TestZipCreateBase64WhenNoOut(t *testing.T) {
	reg := newFilesReg(t)
	dir := t.TempDir()
	a := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(a, []byte("z"), 0o644); err != nil {
		t.Fatal(err)
	}
	tool, _ := reg.Get("zip-create")
	out, err := tool.Run(context.Background(), registry.Input{Args: []string{a}})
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
	if string(raw[:2]) != "PK" {
		t.Fatalf("decoded=%q", raw[:min(8, len(raw))])
	}
}

func TestZipToolRejectsZipSlip(t *testing.T) {
	cases := []struct {
		name  string
		entry string
	}{
		{name: "parent", entry: "../escape.txt"},
		{name: "nested", entry: "ok/../../escape.txt"},
		{name: "absolute", entry: "/tmp/escape.txt"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reg := newFilesReg(t)
			dir := t.TempDir()
			zipPath := filepath.Join(dir, "evil.zip")
			var buf bytes.Buffer
			zw := zip.NewWriter(&buf)
			w, err := zw.Create(tc.entry)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := w.Write([]byte("pwned")); err != nil {
				t.Fatal(err)
			}
			if err := zw.Close(); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(zipPath, buf.Bytes(), 0o644); err != nil {
				t.Fatal(err)
			}
			outDir := filepath.Join(dir, "out")
			tool, _ := reg.Get("zip-tool")
			_, err = tool.Run(context.Background(), registry.Input{
				Flags: map[string]string{"in": zipPath, "out": outDir},
			})
			if err == nil {
				t.Fatal("expected zip-slip rejection")
			}
			if !strings.Contains(err.Error(), "refusing") {
				t.Fatalf("err=%v", err)
			}
		})
	}
}

func newFilesReg(t *testing.T) *registry.Registry {
	t.Helper()
	reg := registry.New(mustCatalog(t))
	files.Register(reg)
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
