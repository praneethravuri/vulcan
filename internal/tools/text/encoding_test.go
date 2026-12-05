package text_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/praneethravuri/vulcan/internal/registry"
)

func TestTextEncodingPolicies(t *testing.T) {
	tool := mustTextTool(t, "text-encoding")
	euro := string([]byte{0xe2, 0x82, 0xac})

	cases := []struct {
		name    string
		in      []byte
		flags   map[string]string
		want    string
		wantErr string
		bomIn   bool
		bomOut  bool
		bad     int
	}{
		{
			name:  "windows-1252 euro to utf-8",
			in:    []byte{0x80},
			flags: map[string]string{"from": "cp1252", "to": "utf-8"},
			want:  euro,
		},
		{
			name:  "latin1 keeps byte 0x80 as control",
			in:    []byte{0x80},
			flags: map[string]string{"from": "latin1", "to": "utf-8"},
			want:  "\u0080",
		},
		{
			name:  "utf-8 euro to windows-1252",
			in:    []byte(euro),
			flags: map[string]string{"from": "utf-8", "to": "windows-1252", "out": "FILE"},
			want:  string([]byte{0x80}),
		},
		{
			name:    "undefined windows-1252 byte errors",
			in:      []byte{'A', 0x81, 'B'},
			flags:   map[string]string{"from": "windows-1252", "to": "utf-8", "invalid": "error"},
			wantErr: "invalid byte",
		},
		{
			name:  "undefined windows-1252 byte replaces",
			in:    []byte{'A', 0x81, 'B'},
			flags: map[string]string{"from": "windows-1252", "to": "utf-8", "invalid": "replace"},
			want:  "A\uFFFDB",
			bad:   1,
		},
		{
			name:  "undefined windows-1252 byte ignored",
			in:    []byte{'A', 0x81, 'B'},
			flags: map[string]string{"from": "windows-1252", "to": "utf-8", "invalid": "ignore"},
			want:  "AB",
			bad:   1,
		},
		{
			name:    "ascii rejects high byte",
			in:      []byte{0xe9},
			flags:   map[string]string{"from": "ascii", "to": "utf-8"},
			wantErr: "invalid byte",
		},
		{
			name:    "cannot encode euro as ascii",
			in:      []byte(euro),
			flags:   map[string]string{"from": "utf-8", "to": "us-ascii"},
			wantErr: "cannot encode",
		},
		{
			name:  "crlf becomes lf",
			in:    []byte("a\r\nb\rc"),
			flags: map[string]string{"from": "utf-8", "to": "utf-8", "newline": "lf"},
			want:  "a\nb\nc",
		},
		{
			name:  "lf becomes crlf",
			in:    []byte("a\nb"),
			flags: map[string]string{"from": "utf-8", "to": "utf-8", "newline": "crlf"},
			want:  "a\r\nb",
		},
		{
			name:   "strip utf-8 bom",
			in:     []byte{0xef, 0xbb, 0xbf, 'A'},
			flags:  map[string]string{"from": "UTF-8", "to": "utf-8", "bom": "strip"},
			want:   "A",
			bomIn:  true,
			bomOut: false,
		},
		{
			name:   "keep utf-8 bom",
			in:     []byte{0xef, 0xbb, 0xbf, 'A'},
			flags:  map[string]string{"from": "utf-8", "to": "utf-8", "bom": "keep"},
			want:   "\uFEFFA",
			bomIn:  true,
			bomOut: true,
		},
		{
			name:   "add utf-8 bom",
			in:     []byte("A"),
			flags:  map[string]string{"from": "utf-8", "to": "utf-8", "bom": "add"},
			want:   "\uFEFFA",
			bomIn:  false,
			bomOut: true,
		},
		{
			name:  "utf-16le to utf-8",
			in:    []byte{0x68, 0x00, 0x69, 0x00},
			flags: map[string]string{"from": "utf-16le", "to": "utf-8"},
			want:  "hi",
		},
		{
			name:   "utf-16 bom selects little endian and strips",
			in:     []byte{0xff, 0xfe, 0x68, 0x00, 0x69, 0x00},
			flags:  map[string]string{"from": "utf-16", "to": "utf-8", "bom": "strip"},
			want:   "hi",
			bomIn:  true,
			bomOut: false,
		},
		{
			name:   "utf-16 bom kept as character",
			in:     []byte{0xfe, 0xff, 0x00, 0x68},
			flags:  map[string]string{"from": "utf-16", "to": "utf-8", "bom": "keep"},
			want:   "\uFEFFh",
			bomIn:  true,
			bomOut: true,
		},
		{
			name:    "utf-16 without bom is rejected",
			in:      []byte{0x68, 0x00},
			flags:   map[string]string{"from": "utf-16", "to": "utf-8"},
			wantErr: "BOM",
		},
		{
			name:    "utf-32 bom is rejected",
			in:      []byte{0xff, 0xfe, 0x00, 0x00, 0x68, 0x00},
			flags:   map[string]string{"from": "utf-16le", "to": "utf-8"},
			wantErr: "utf-32",
		},
		{
			name:    "odd utf-16 length",
			in:      []byte{0x68, 0x00, 0x69},
			flags:   map[string]string{"from": "utf-16le", "to": "utf-8"},
			wantErr: "invalid byte",
		},
		{
			name:    "invalid utf-8",
			in:      []byte{'A', 0xff},
			flags:   map[string]string{"from": "utf-8", "to": "utf-8"},
			wantErr: "invalid byte",
		},
		{
			name:    "unknown encoding",
			in:      []byte("A"),
			flags:   map[string]string{"from": "shift_jis", "to": "utf-8"},
			wantErr: "unsupported encoding",
		},
		{
			name:    "bom add rejected for latin1",
			in:      []byte("A"),
			flags:   map[string]string{"from": "utf-8", "to": "latin1", "bom": "add"},
			wantErr: "--bom add",
		},
		{
			name:    "missing from",
			in:      []byte("A"),
			flags:   map[string]string{"to": "utf-8"},
			wantErr: "--from",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			flags := copyFlags(tc.flags)
			var outPath string
			if flags["out"] == "FILE" {
				outPath = filepath.Join(t.TempDir(), "out.bin")
				flags["out"] = outPath
			}
			out, err := tool.Run(context.Background(), registry.Input{
				Stdin: bytes.NewReader(tc.in),
				Flags: flags,
			})
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("err=%v", err)
				}
				if out.Stdout != "" {
					t.Fatalf("partial stdout %q", out.Stdout)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			got := out.Stdout
			if outPath != "" {
				raw, readErr := os.ReadFile(outPath)
				if readErr != nil {
					t.Fatal(readErr)
				}
				got = string(raw)
			} else if out.Meta["encoding"] == "base64" {
				raw, decErr := base64.StdEncoding.DecodeString(strings.TrimSpace(out.Stdout))
				if decErr != nil {
					t.Fatal(decErr)
				}
				got = string(raw)
			}
			if got != tc.want {
				t.Fatalf("got %q want %q", got, tc.want)
			}
			if out.Meta["from"] == "" || out.Meta["to"] == "" || out.Meta["bom"] == "" || out.Meta["newline"] == "" || out.Meta["invalid"] == "" {
				t.Fatalf("policy meta=%v", out.Meta)
			}
			if out.Meta["input_bom"] != tc.bomIn || out.Meta["output_bom"] != tc.bomOut {
				t.Fatalf("bom meta=%v", out.Meta)
			}
			if n, ok := out.Meta["invalid_count"].(int); !ok || n != tc.bad {
				t.Fatalf("invalid_count=%v want %d", out.Meta["invalid_count"], tc.bad)
			}
		})
	}
}

func TestTextEncodingUTF16FileRoundTrip(t *testing.T) {
	tool := mustTextTool(t, "text-encoding")
	dir := t.TempDir()
	path := filepath.Join(dir, "hi.txt")
	out, err := tool.Run(context.Background(), registry.Input{
		Stdin: strings.NewReader("😀"),
		Flags: map[string]string{"from": "utf-8", "to": "utf-16le", "bom": "add", "out": path},
	})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := []byte{0xff, 0xfe, 0x3d, 0xd8, 0x00, 0xde}
	if !bytes.Equal(raw, want) {
		t.Fatalf("file %x", raw)
	}
	if out.Meta["output_bom"] != true {
		t.Fatalf("meta=%v", out.Meta)
	}
	back, err := tool.Run(context.Background(), registry.Input{
		Stdin: bytes.NewReader(raw),
		Flags: map[string]string{"from": "utf-16le", "to": "utf-8", "bom": "strip"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if back.Stdout != "😀" {
		t.Fatalf("stdout=%q", back.Stdout)
	}
}

func TestTextEncodingDefaults(t *testing.T) {
	tool := mustTextTool(t, "text-encoding")
	out, err := tool.Run(context.Background(), registry.Input{
		Args:  []string{"Ab"},
		Flags: map[string]string{"from": "utf-8", "to": "utf-8"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.Stdout != "Ab" {
		t.Fatalf("stdout=%q", out.Stdout)
	}
	if out.Meta["bom"] != "strip" || out.Meta["newline"] != "keep" || out.Meta["invalid"] != "error" {
		t.Fatalf("meta=%v", out.Meta)
	}
	if out.ContentType != "text/plain" {
		t.Fatalf("content_type=%q", out.ContentType)
	}
}

func copyFlags(in map[string]string) map[string]string {
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}
