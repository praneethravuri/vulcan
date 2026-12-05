package files_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/praneethravuri/vulcan/internal/registry"
)

func TestP2FileToolsRegistered(t *testing.T) {
	reg := newFilesReg(t)
	for _, id := range []string{"checksum-verify", "archive-inspect", "gzip"} {
		tool, ok := reg.Get(id)
		if !ok {
			t.Fatalf("missing catalog id %s", id)
		}
		if tool.Status != registry.StatusImplemented || tool.Run == nil {
			t.Fatalf("%s status=%s run_nil=%v", id, tool.Status, tool.Run == nil)
		}
	}
}

func TestChecksumVerifyMatchMismatchMissing(t *testing.T) {
	reg := newFilesReg(t)
	dir := t.TempDir()
	good := filepath.Join(dir, "good.txt")
	bad := filepath.Join(dir, "bad.txt")
	spaced := filepath.Join(dir, "my file.txt")
	payload := []byte("hash-me")
	if err := os.WriteFile(good, payload, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bad, payload, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(spaced, []byte("space"), 0o644); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(payload)
	goodHex := hex.EncodeToString(sum[:])
	spaceSum := sha256.Sum256([]byte("space"))
	spaceHex := hex.EncodeToString(spaceSum[:])
	missing := filepath.Join(dir, "gone.txt")
	manifest := strings.Join([]string{
		"# comment",
		"",
		goodHex + "  " + good,
		strings.Repeat("ab", 32) + " *" + bad,
		goodHex + "  " + missing,
		spaceHex + "  " + spaced,
		"not-a-checksum",
	}, "\n") + "\n"

	tool, _ := reg.Get("checksum-verify")
	out, err := tool.Run(context.Background(), registry.Input{
		Stdin: strings.NewReader(manifest),
		Flags: map[string]string{"algo": "sha256"},
	})
	if err == nil || !strings.Contains(err.Error(), "checksum verification failed") {
		t.Fatalf("want verification failure, err=%v", err)
	}
	report := decodeChecksumReport(t, out.Stdout)
	if report.Algo != "sha256" || report.OK || report.Matches != 2 || report.Missing != 1 || report.Failures != 2 {
		t.Fatalf("report=%+v", report)
	}
	byPath := map[string]checksumFileJSON{}
	for _, f := range report.Files {
		byPath[f.Path] = f
	}
	if byPath[good].Status != "match" || byPath[good].Actual != goodHex {
		t.Fatalf("good=%+v", byPath[good])
	}
	if byPath[bad].Status != "failure" || byPath[bad].Reason != "mismatch" || byPath[bad].Actual != goodHex {
		t.Fatalf("bad=%+v", byPath[bad])
	}
	if byPath[missing].Status != "missing" || byPath[missing].Actual != "" {
		t.Fatalf("missing=%+v", byPath[missing])
	}
	if byPath[spaced].Status != "match" {
		t.Fatalf("spaced=%+v", byPath[spaced])
	}
	if byPath["not-a-checksum"].Status != "failure" || byPath["not-a-checksum"].Reason != "bad-line" {
		t.Fatalf("bad line=%+v", byPath["not-a-checksum"])
	}
	if out.Meta["ok"] != false || out.Meta["matches"] != 2 {
		t.Fatalf("meta=%v", out.Meta)
	}
	if out.ContentType != "application/json" {
		t.Fatalf("content type %q", out.ContentType)
	}
}

func TestChecksumVerifySHA512AndRejectsOtherAlgos(t *testing.T) {
	reg := newFilesReg(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "f.bin")
	payload := []byte("sha512")
	if err := os.WriteFile(path, payload, 0o644); err != nil {
		t.Fatal(err)
	}
	sum := sha512.Sum512(payload)
	manifest := hex.EncodeToString(sum[:]) + "  " + path + "\n"
	tool, _ := reg.Get("checksum-verify")
	out, err := tool.Run(context.Background(), registry.Input{
		Stdin: strings.NewReader(manifest),
		Flags: map[string]string{"algo": "SHA512"},
	})
	if err != nil {
		t.Fatal(err)
	}
	report := decodeChecksumReport(t, out.Stdout)
	if !report.OK || report.Matches != 1 || report.Algo != "sha512" {
		t.Fatalf("report=%+v", report)
	}
	for _, algo := range []string{"sha1", "sha384", "md5"} {
		_, err := tool.Run(context.Background(), registry.Input{
			Stdin: strings.NewReader(manifest),
			Flags: map[string]string{"algo": algo},
		})
		if err == nil || !strings.Contains(err.Error(), "unsupported algo") {
			t.Fatalf("algo %s err=%v", algo, err)
		}
	}
}

func TestArchiveInspectZipTarAndGzip(t *testing.T) {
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
	zipPath := filepath.Join(dir, "out.zip")
	create, _ := reg.Get("zip-create")
	if _, err := create.Run(context.Background(), registry.Input{
		Args:  []string{a, b},
		Flags: map[string]string{"out": zipPath},
	}); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	tool, _ := reg.Get("archive-inspect")
	zipOut, err := tool.Run(context.Background(), registry.Input{
		Flags: map[string]string{"in": zipPath, "format": "zip"},
	})
	if err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(after) != len(before) {
		t.Fatalf("inspect wrote files: before %d after %d", len(before), len(after))
	}
	zipReport := decodeArchive(t, zipOut.Stdout)
	if zipReport.Format != "zip" || zipReport.Count != 2 {
		t.Fatalf("zip=%+v", zipReport)
	}
	names := map[string]bool{}
	for _, e := range zipReport.Entries {
		names[e.Name] = true
		if e.UncompressedSize == 0 {
			t.Fatalf("entry=%+v", e)
		}
	}
	if !names["a.txt"] || !names["b.txt"] {
		t.Fatalf("entries=%v", zipReport.Entries)
	}
	browser, _ := reg.Get("zip-browser")
	listed, err := browser.Run(context.Background(), registry.Input{
		Flags: map[string]string{"in": zipPath},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(listed.Stdout, "a.txt") {
		t.Fatalf("zip-browser stdout=%q", listed.Stdout)
	}

	tarRaw := buildTar(t)
	tarOut, err := tool.Run(context.Background(), registry.Input{
		Stdin: bytes.NewReader(tarRaw),
		Flags: map[string]string{"format": "tar"},
	})
	if err != nil {
		t.Fatal(err)
	}
	tarReport := decodeArchive(t, tarOut.Stdout)
	if tarReport.Format != "tar" || tarReport.Count != 2 {
		t.Fatalf("tar=%+v", tarReport)
	}
	var fileEntry, linkEntry archiveEntryJSON
	for _, e := range tarReport.Entries {
		switch e.Name {
		case "a.txt":
			fileEntry = e
		case "link":
			linkEntry = e
		}
	}
	if fileEntry.Type != "file" || fileEntry.Size != 5 {
		t.Fatalf("file=%+v", fileEntry)
	}
	if linkEntry.Type != "symlink" || linkEntry.Linkname != "a.txt" {
		t.Fatalf("link=%+v", linkEntry)
	}

	payload := []byte("hello")
	gz := buildGzip(t, "note.txt", payload)
	gzOut, err := tool.Run(context.Background(), registry.Input{Stdin: bytes.NewReader(gz)})
	if err != nil {
		t.Fatal(err)
	}
	gzReport := decodeGzipInspect(t, gzOut.Stdout)
	if gzReport.Format != "gzip" || gzReport.Name != "note.txt" || gzReport.ISize != uint32(len(payload)) {
		t.Fatalf("gzip=%+v", gzReport)
	}
	if gzReport.Method != 8 || gzReport.CompressedBytes != len(gz) || gzReport.MTime != 0 {
		t.Fatalf("gzip=%+v", gzReport)
	}
	wantCRC := fmt.Sprintf("%08x", crc32.ChecksumIEEE(payload))
	if gzReport.CRC32 != wantCRC {
		t.Fatalf("crc=%s want=%s", gzReport.CRC32, wantCRC)
	}
	if gzOut.Meta["format"] != "gzip" {
		t.Fatalf("meta=%v", gzOut.Meta)
	}

	wrapped := gzipBytes(t, tarRaw)
	wrappedOut, err := tool.Run(context.Background(), registry.Input{Stdin: bytes.NewReader(wrapped)})
	if err != nil {
		t.Fatal(err)
	}
	if decodeGzipInspect(t, wrappedOut.Stdout).Format != "gzip" {
		t.Fatalf("stdout=%s", wrappedOut.Stdout)
	}
}

func TestArchiveInspectRejectsMismatchAndUnknown(t *testing.T) {
	reg := newFilesReg(t)
	tool, _ := reg.Get("archive-inspect")
	gz := buildGzip(t, "", []byte("x"))
	_, err := tool.Run(context.Background(), registry.Input{
		Stdin: bytes.NewReader(gz),
		Flags: map[string]string{"format": "tar"},
	})
	if err == nil || !strings.Contains(err.Error(), "does not match") {
		t.Fatalf("err=%v", err)
	}
	_, err = tool.Run(context.Background(), registry.Input{
		Stdin: bytes.NewReader([]byte("hello")),
	})
	if err == nil || !strings.Contains(err.Error(), "unrecognized archive") {
		t.Fatalf("err=%v", err)
	}
	_, err = tool.Run(context.Background(), registry.Input{
		Stdin: bytes.NewReader([]byte("PK\x03\x04garbage")),
	})
	if err == nil || !strings.Contains(err.Error(), "zip") {
		t.Fatalf("err=%v", err)
	}
}

func TestGzipCompressDecompressAndLimit(t *testing.T) {
	reg := newFilesReg(t)
	tool, _ := reg.Get("gzip")
	payload := []byte("gzip-me")
	comp, err := tool.Run(context.Background(), registry.Input{
		Stdin: bytes.NewReader(payload),
	})
	if err != nil {
		t.Fatal(err)
	}
	if comp.ContentType != "application/gzip" || comp.Meta["mode"] != "compress" || comp.Meta["encoding"] != "base64" {
		t.Fatalf("meta=%v type=%s", comp.Meta, comp.ContentType)
	}
	raw := decodeBase64(t, comp.Stdout)
	if len(raw) < 2 || raw[0] != 0x1f || raw[1] != 0x8b {
		t.Fatalf("not gzip: %x", raw[:min(8, len(raw))])
	}
	dec, err := tool.Run(context.Background(), registry.Input{
		Stdin: bytes.NewReader(raw),
		Flags: map[string]string{"mode": "decode"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if dec.ContentType != "application/octet-stream" || dec.Meta["mode"] != "decompress" {
		t.Fatalf("meta=%v type=%s", dec.Meta, dec.ContentType)
	}
	if !bytes.Equal(decodeBase64(t, dec.Stdout), payload) {
		t.Fatalf("stdout=%q", dec.Stdout)
	}

	dir := t.TempDir()
	src := filepath.Join(dir, "note.txt")
	if err := os.WriteFile(src, payload, 0o644); err != nil {
		t.Fatal(err)
	}
	outPath := filepath.Join(dir, "out.gz")
	written, err := tool.Run(context.Background(), registry.Input{
		Flags: map[string]string{"in": src, "mode": "encode", "out": outPath},
	})
	if err != nil {
		t.Fatal(err)
	}
	if written.Stdout != "" || written.Meta["path"] != outPath {
		t.Fatalf("meta=%v stdout=%q", written.Meta, written.Stdout)
	}
	disk, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	if disk[0] != 0x1f || disk[1] != 0x8b {
		t.Fatalf("file=%x", disk[:min(8, len(disk))])
	}
	zr, err := gzip.NewReader(bytes.NewReader(disk))
	if err != nil {
		t.Fatal(err)
	}
	if zr.Name != "note.txt" {
		t.Fatalf("name=%q", zr.Name)
	}
	_ = zr.Close()

	plainPath := filepath.Join(dir, "plain.txt")
	if _, err := tool.Run(context.Background(), registry.Input{
		Stdin: bytes.NewReader(disk),
		Flags: map[string]string{"mode": "decompress", "out": plainPath},
	}); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(plainPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("got %q", got)
	}

	big := bytes.Repeat([]byte("a"), 100)
	packed, err := tool.Run(context.Background(), registry.Input{Stdin: bytes.NewReader(big)})
	if err != nil {
		t.Fatal(err)
	}
	packedRaw := decodeBase64(t, packed.Stdout)
	limited := filepath.Join(dir, "limited.bin")
	_, err = tool.Run(context.Background(), registry.Input{
		Stdin: bytes.NewReader(packedRaw),
		Flags: map[string]string{"mode": "decompress", "limit": "10", "out": limited},
	})
	if err == nil || !strings.Contains(err.Error(), "exceeds limit") {
		t.Fatalf("err=%v", err)
	}
	if _, statErr := os.Stat(limited); !os.IsNotExist(statErr) {
		t.Fatalf("partial output stat=%v", statErr)
	}
	exact, err := tool.Run(context.Background(), registry.Input{
		Stdin: bytes.NewReader(packedRaw),
		Flags: map[string]string{"mode": "decompress", "limit": "100"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(decodeBase64(t, exact.Stdout), big) {
		t.Fatal("exact limit mismatch")
	}
	maxed, err := tool.Run(context.Background(), registry.Input{
		Stdin: bytes.NewReader(packedRaw),
		Flags: map[string]string{"mode": "decompress", "limit": strconv.FormatInt(math.MaxInt64, 10)},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(decodeBase64(t, maxed.Stdout), big) {
		t.Fatal("max limit mismatch")
	}
	_, err = tool.Run(context.Background(), registry.Input{
		Stdin: bytes.NewReader(packedRaw),
		Flags: map[string]string{"mode": "decompress", "limit": "0"},
	})
	if err == nil {
		t.Fatal("expected invalid limit")
	}
	_, err = tool.Run(context.Background(), registry.Input{
		Stdin: bytes.NewReader([]byte("not gzip")),
		Flags: map[string]string{"mode": "decompress"},
	})
	if err == nil {
		t.Fatal("expected gzip error")
	}
	_, err = tool.Run(context.Background(), registry.Input{
		Stdin: bytes.NewReader(payload),
		Flags: map[string]string{"mode": "explode"},
	})
	if err == nil || !strings.Contains(err.Error(), "unsupported mode") {
		t.Fatalf("err=%v", err)
	}
}

func TestChecksumVerifyEmptyManifest(t *testing.T) {
	reg := newFilesReg(t)
	tool, _ := reg.Get("checksum-verify")
	_, err := tool.Run(context.Background(), registry.Input{
		Stdin: strings.NewReader("# nothing\n\n"),
	})
	if err == nil || !strings.Contains(err.Error(), "no checksums") {
		t.Fatalf("err=%v", err)
	}
}

type checksumFileJSON struct {
	Path     string `json:"path"`
	Status   string `json:"status"`
	Expected string `json:"expected"`
	Actual   string `json:"actual"`
	Reason   string `json:"reason"`
}

type checksumReportJSON struct {
	Algo     string             `json:"algo"`
	OK       bool               `json:"ok"`
	Matches  int                `json:"matches"`
	Missing  int                `json:"missing"`
	Failures int                `json:"failures"`
	Files    []checksumFileJSON `json:"files"`
}

func buildTar(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	body := []byte("alpha")
	hdr := &tar.Header{
		Name:     "a.txt",
		Mode:     0o644,
		Size:     int64(len(body)),
		ModTime:  time.Unix(1_700_000_000, 0).UTC(),
		Typeflag: tar.TypeReg,
		Format:   tar.FormatUSTAR,
	}
	if err := tw.WriteHeader(hdr); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(body); err != nil {
		t.Fatal(err)
	}
	link := &tar.Header{
		Name:     "link",
		Mode:     0o777,
		Typeflag: tar.TypeSymlink,
		Linkname: "a.txt",
		Format:   tar.FormatUSTAR,
	}
	if err := tw.WriteHeader(link); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func buildGzip(t *testing.T, name string, payload []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := gzip.NewWriter(&buf)
	w.Name = name
	w.ModTime = time.Time{}
	if _, err := w.Write(payload); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func gzipBytes(t *testing.T, payload []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := gzip.NewWriter(&buf)
	if _, err := w.Write(payload); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

type archiveEntryJSON struct {
	Name             string `json:"name"`
	CompressedSize   int64  `json:"compressed_size"`
	UncompressedSize int64  `json:"uncompressed_size"`
	Size             int64  `json:"size"`
	Type             string `json:"type"`
	Linkname         string `json:"linkname"`
}

type archiveReportJSON struct {
	Format  string             `json:"format"`
	Count   int                `json:"count"`
	Entries []archiveEntryJSON `json:"entries"`
}

type gzipInspectJSON struct {
	Format          string `json:"format"`
	CompressedBytes int    `json:"compressed_bytes"`
	Method          int    `json:"method"`
	Name            string `json:"name"`
	MTime           int64  `json:"mtime"`
	CRC32           string `json:"crc32"`
	ISize           uint32 `json:"isize"`
}

func decodeArchive(t *testing.T, stdout string) archiveReportJSON {
	t.Helper()
	var report archiveReportJSON
	if err := json.Unmarshal([]byte(stdout), &report); err != nil {
		t.Fatalf("stdout=%q err=%v", stdout, err)
	}
	return report
}

func decodeGzipInspect(t *testing.T, stdout string) gzipInspectJSON {
	t.Helper()
	var report gzipInspectJSON
	if err := json.Unmarshal([]byte(stdout), &report); err != nil {
		t.Fatalf("stdout=%q err=%v", stdout, err)
	}
	return report
}

func decodeBase64(t *testing.T, stdout string) []byte {
	t.Helper()
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(stdout))
	if err != nil {
		t.Fatalf("stdout=%q err=%v", stdout, err)
	}
	return raw
}

func decodeChecksumReport(t *testing.T, stdout string) checksumReportJSON {
	t.Helper()
	var report checksumReportJSON
	if err := json.Unmarshal([]byte(stdout), &report); err != nil {
		t.Fatalf("stdout=%q err=%v", stdout, err)
	}
	return report
}
