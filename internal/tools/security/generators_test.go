package security_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
	"unicode"

	"github.com/praneethravuri/vulcan/internal/catalog"
	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/tools/security"
)

func TestGeneratorsRejectZeroLength(t *testing.T) {
	cases := []struct {
		id    string
		flags map[string]string
	}{
		{"password-generator", map[string]string{"length": "0"}},
		{"pin-generator", map[string]string{"length": "0"}},
		{"passphrase-generator", map[string]string{"count": "0"}},
		{"passphrase-generator", map[string]string{"words": "0"}},
	}
	for _, tc := range cases {
		tool := mustSecTool(t, tc.id)
		_, err := tool.Run(context.Background(), registry.Input{Flags: tc.flags})
		if err == nil || !strings.Contains(err.Error(), ">= 1") {
			t.Fatalf("%s flags=%v err=%v", tc.id, tc.flags, err)
		}
	}
}

func TestPasswordGeneratorLengthAndCharset(t *testing.T) {
	tool := mustSecTool(t, "password-generator")
	out, err := tool.Run(context.Background(), registry.Input{
		Flags: map[string]string{"length": "24", "charset": "hex"},
	})
	if err != nil {
		t.Fatal(err)
	}
	got := strings.TrimSpace(out.Stdout)
	if len(got) != 24 {
		t.Fatalf("len=%d want 24", len(got))
	}
	for _, r := range got {
		if !strings.ContainsRune("0123456789abcdef", r) {
			t.Fatalf("non-hex rune %q in %q", r, got)
		}
	}
	if out.ContentType != "text/plain" {
		t.Fatalf("content type %q", out.ContentType)
	}
	if out.Meta["length"] != 24 || out.Meta["charset"] != "hex" {
		t.Fatalf("meta=%v", out.Meta)
	}
}

func TestPasswordGeneratorDefaultLength(t *testing.T) {
	tool := mustSecTool(t, "password-generator")
	out, err := tool.Run(context.Background(), registry.Input{})
	if err != nil {
		t.Fatal(err)
	}
	if len(strings.TrimSpace(out.Stdout)) != 16 {
		t.Fatalf("default len=%d want 16", len(strings.TrimSpace(out.Stdout)))
	}
}

func TestPasswordGeneratorUnknownCharset(t *testing.T) {
	tool := mustSecTool(t, "password-generator")
	_, err := tool.Run(context.Background(), registry.Input{
		Flags: map[string]string{"charset": "emoji"},
	})
	if err == nil || !strings.Contains(err.Error(), "unknown charset") {
		t.Fatalf("err=%v", err)
	}
}

func TestPinGeneratorDigits(t *testing.T) {
	tool := mustSecTool(t, "pin-generator")
	out, err := tool.Run(context.Background(), registry.Input{
		Flags: map[string]string{"length": "8"},
	})
	if err != nil {
		t.Fatal(err)
	}
	got := strings.TrimSpace(out.Stdout)
	if len(got) != 8 {
		t.Fatalf("len=%d", len(got))
	}
	for _, r := range got {
		if !unicode.IsDigit(r) {
			t.Fatalf("non-digit %q", r)
		}
	}
}

func TestPassphraseGeneratorCountAndWordsAlias(t *testing.T) {
	tool := mustSecTool(t, "passphrase-generator")

	out, err := tool.Run(context.Background(), registry.Input{
		Flags: map[string]string{"count": "3"},
	})
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(strings.TrimSpace(out.Stdout), "-")
	if len(parts) != 3 {
		t.Fatalf("count parts=%v", parts)
	}
	if out.Meta["words"] != 3 {
		t.Fatalf("meta=%v", out.Meta)
	}

	out, err = tool.Run(context.Background(), registry.Input{
		Flags: map[string]string{"words": "5"},
	})
	if err != nil {
		t.Fatal(err)
	}
	parts = strings.Split(strings.TrimSpace(out.Stdout), "-")
	if len(parts) != 5 {
		t.Fatalf("words parts=%v", parts)
	}

	out, err = tool.Run(context.Background(), registry.Input{
		Flags: map[string]string{"count": "2", "words": "9"},
	})
	if err != nil {
		t.Fatal(err)
	}
	parts = strings.Split(strings.TrimSpace(out.Stdout), "-")
	if len(parts) != 2 {
		t.Fatalf("count wins over words: parts=%v", parts)
	}
}

func TestJWTDecoderPreservesLargeInt(t *testing.T) {
	tool := mustSecTool(t, "jwt-decoder")
	token := "eyJhbGciOiJub25lIn0.eyJuIjo5MDA3MTk5MjU0NzQwOTkzfQ."
	out, err := tool.Run(context.Background(), registry.Input{Args: []string{token}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.Stdout, "9007199254740993") {
		t.Fatalf("lost precision: %q", out.Stdout)
	}
	if out.ContentType != "application/json" {
		t.Fatalf("content type %q", out.ContentType)
	}
}

func TestJWTDecoderRejectsShortToken(t *testing.T) {
	tool := mustSecTool(t, "jwt-decoder")
	_, err := tool.Run(context.Background(), registry.Input{Args: []string{"onlyone"}})
	if err == nil || !strings.Contains(err.Error(), "header.payload") {
		t.Fatalf("err=%v", err)
	}
}

func TestRandomBase64AndHex(t *testing.T) {
	cases := []struct {
		id      string
		defLen  int
		flags   map[string]string
		wantLen int
		decode  func(string) ([]byte, error)
	}{
		{"random-base64", 32, nil, 32, base64.StdEncoding.DecodeString},
		{"random-hex", 16, nil, 16, hex.DecodeString},
		{"random-base64", 32, map[string]string{"length": "8"}, 8, base64.StdEncoding.DecodeString},
		{"random-hex", 16, map[string]string{"length": "4"}, 4, hex.DecodeString},
	}
	for _, tc := range cases {
		tool := mustSecTool(t, tc.id)
		out, err := tool.Run(context.Background(), registry.Input{Flags: tc.flags})
		if err != nil {
			t.Fatalf("%s flags=%v err=%v", tc.id, tc.flags, err)
		}
		raw, err := tc.decode(strings.TrimSpace(out.Stdout))
		if err != nil {
			t.Fatalf("%s decode: %v stdout=%q", tc.id, err, out.Stdout)
		}
		if len(raw) != tc.wantLen {
			t.Fatalf("%s bytes=%d want %d", tc.id, len(raw), tc.wantLen)
		}
	}

	for _, id := range []string{"random-base64", "random-hex"} {
		tool := mustSecTool(t, id)
		_, err := tool.Run(context.Background(), registry.Input{
			Flags: map[string]string{"length": "0"},
		})
		if err == nil || !strings.Contains(err.Error(), "invalid --length") {
			t.Fatalf("%s invalid length err=%v", id, err)
		}
		_, err = tool.Run(context.Background(), registry.Input{
			Flags: map[string]string{"length": "x"},
		})
		if err == nil || !strings.Contains(err.Error(), "invalid --length") {
			t.Fatalf("%s bad length err=%v", id, err)
		}
	}
}

func TestExifViewerAndRemover(t *testing.T) {
	viewer := mustSecTool(t, "exif-viewer")
	remover := mustSecTool(t, "exif-remover")

	out, err := viewer.Run(context.Background(), registry.Input{
		Stdin: bytes.NewReader([]byte("not-a-jpeg")),
	})
	if err != nil {
		t.Fatal(err)
	}
	var tags map[string]any
	if err := json.Unmarshal([]byte(out.Stdout), &tags); err != nil {
		t.Fatal(err)
	}
	if tags["format"] != "unknown" || tags["exif"] != false {
		t.Fatalf("tags=%v", tags)
	}

	plain := []byte{0xff, 0xd8, 0xff, 0xd9}
	out, err = viewer.Run(context.Background(), registry.Input{Stdin: bytes.NewReader(plain)})
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(out.Stdout), &tags); err != nil {
		t.Fatal(err)
	}
	if tags["format"] != "jpeg" || tags["exif"] != false {
		t.Fatalf("plain jpeg tags=%v", tags)
	}

	withExif := jpegWithExifAPP1()
	out, err = viewer.Run(context.Background(), registry.Input{Stdin: bytes.NewReader(withExif)})
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(out.Stdout), &tags); err != nil {
		t.Fatal(err)
	}
	if tags["format"] != "jpeg" || tags["exif"] != true {
		t.Fatalf("exif jpeg tags=%v", tags)
	}

	stripped, err := remover.Run(context.Background(), registry.Input{Stdin: bytes.NewReader(withExif)})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(stripped.Stdout))
	if err != nil {
		t.Fatal(err)
	}
	out, err = viewer.Run(context.Background(), registry.Input{Stdin: bytes.NewReader(raw)})
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(out.Stdout), &tags); err != nil {
		t.Fatal(err)
	}
	if tags["exif"] != false {
		t.Fatalf("expected exif stripped, tags=%v", tags)
	}

	_, err = remover.Run(context.Background(), registry.Input{
		Stdin: bytes.NewReader([]byte("nope")),
	})
	if err == nil || !strings.Contains(err.Error(), "not a JPEG") {
		t.Fatalf("remover err=%v", err)
	}
}

func jpegWithExifAPP1() []byte {
	payload := append([]byte("Exif\x00\x00"), bytes.Repeat([]byte{0x00}, 8)...)
	segLen := len(payload) + 2
	var b bytes.Buffer
	b.Write([]byte{0xff, 0xd8})
	b.Write([]byte{0xff, 0xe1, byte(segLen >> 8), byte(segLen)})
	b.Write(payload)
	b.Write([]byte{0xff, 0xd9})
	return b.Bytes()
}

func mustSecTool(t *testing.T, id string) *registry.Tool {
	t.Helper()
	file, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	reg := registry.New(file)
	security.Register(reg)
	tool, ok := reg.Get(id)
	if !ok {
		t.Fatalf("missing %s", id)
	}
	return tool
}
