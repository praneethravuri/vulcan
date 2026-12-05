package text

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

type codecKind int

const (
	kindUTF8 codecKind = iota
	kindUTF16
	kindUTF16LE
	kindUTF16BE
	kindASCII
	kindCharmap
)

type codecSpec struct {
	id    string
	names []string
	kind  codecKind
	cmap  *charmap.Charmap
}

var codecTable = []codecSpec{
	{id: "ascii", names: []string{"ascii", "us-ascii"}, kind: kindASCII},
	{id: "latin1", names: []string{"latin1", "latin-1", "iso-8859-1", "iso8859-1"}, kind: kindCharmap, cmap: charmap.ISO8859_1},
	{id: "utf-16", names: []string{"utf-16", "utf16"}, kind: kindUTF16},
	{id: "utf-16be", names: []string{"utf-16be", "utf16be", "utf-16-be"}, kind: kindUTF16BE},
	{id: "utf-16le", names: []string{"utf-16le", "utf16le", "utf-16-le"}, kind: kindUTF16LE},
	{id: "utf-8", names: []string{"utf-8", "utf8"}, kind: kindUTF8},
	{id: "windows-1252", names: []string{"windows-1252", "cp1252", "windows1252"}, kind: kindCharmap, cmap: charmap.Windows1252},
}

func textEncoding(ctx context.Context, in registry.Input) (registry.Output, error) {
	from, err := lookupCodec(toolutil.Flag(in, "from", ""))
	if err != nil {
		return registry.Output{}, err
	}
	to, err := lookupCodec(toolutil.Flag(in, "to", ""))
	if err != nil {
		return registry.Output{}, err
	}
	if from.id == "" {
		return registry.Output{}, fmt.Errorf("--from is required")
	}
	if to.id == "" {
		return registry.Output{}, fmt.Errorf("--to is required")
	}
	bom := strings.ToLower(toolutil.Flag(in, "bom", "strip"))
	newline := strings.ToLower(toolutil.Flag(in, "newline", "keep"))
	invalid := strings.ToLower(toolutil.Flag(in, "invalid", "error"))
	if err := oneOf("bom", bom, "strip", "keep", "add"); err != nil {
		return registry.Output{}, err
	}
	if err := oneOf("newline", newline, "keep", "lf", "crlf", "cr"); err != nil {
		return registry.Output{}, err
	}
	if err := oneOf("invalid", invalid, "error", "replace", "ignore"); err != nil {
		return registry.Output{}, err
	}
	raw, err := readRaw(in)
	if err != nil {
		return registry.Output{}, err
	}
	data, meta, err := transcode(raw, from, to, bom, newline, invalid)
	if err != nil {
		return registry.Output{}, err
	}
	return emitTranscoded(in, data, to, meta)
}

func lookupCodec(name string) (codecSpec, error) {
	if strings.TrimSpace(name) == "" {
		return codecSpec{}, nil
	}
	key := strings.ToLower(strings.TrimSpace(name))
	key = strings.ReplaceAll(key, "_", "-")
	for _, c := range codecTable {
		for _, n := range c.names {
			if n == key {
				return c, nil
			}
		}
	}
	return codecSpec{}, fmt.Errorf("unsupported encoding %q (ascii|latin1|utf-16|utf-16be|utf-16le|utf-8|windows-1252)", name)
}

func oneOf(flag, value string, allowed ...string) error {
	for _, a := range allowed {
		if value == a {
			return nil
		}
	}
	return fmt.Errorf("unsupported --%s %q (%s)", flag, value, strings.Join(allowed, "|"))
}

func readRaw(in registry.Input) ([]byte, error) {
	if path := toolutil.Flag(in, "in", ""); path != "" {
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read --in: %w", err)
		}
		return b, nil
	}
	if in.Stdin != nil {
		b, err := io.ReadAll(in.Stdin)
		if err != nil {
			return nil, fmt.Errorf("read stdin: %w", err)
		}
		if len(b) > 0 || len(in.Args) == 0 {
			return b, nil
		}
	}
	if len(in.Args) > 0 {
		return []byte(strings.Join(in.Args, " ")), nil
	}
	return nil, fmt.Errorf("no input: provide --in, stdin, or args")
}

func transcode(raw []byte, from, to codecSpec, bom, newline, invalid string) ([]byte, map[string]any, error) {
	if bom == "add" && !bomCodec(to.kind) {
		return nil, nil, fmt.Errorf("--bom add is not valid for %s", to.id)
	}
	body, inputBOM, le, err := splitSignature(raw, from, bom)
	if err != nil {
		return nil, nil, err
	}
	text, bad, err := decodeCodec(body, from, le, invalid)
	if err != nil {
		return nil, nil, err
	}
	text, err = applyNewlines(text, newline)
	if err != nil {
		return nil, nil, err
	}
	encoded, more, err := encodeCodec(text, to, invalid)
	if err != nil {
		return nil, nil, err
	}
	bad += more
	encoded, err = applyOutputBOM(encoded, to, bom)
	if err != nil {
		return nil, nil, err
	}
	meta := map[string]any{
		"from":          from.id,
		"to":            to.id,
		"bom":           bom,
		"newline":       newline,
		"invalid":       invalid,
		"input_bom":     inputBOM,
		"output_bom":    hasBOM(encoded, to.kind),
		"invalid_count": bad,
	}
	return encoded, meta, nil
}

func bomCodec(kind codecKind) bool {
	switch kind {
	case kindUTF8, kindUTF16, kindUTF16LE, kindUTF16BE:
		return true
	default:
		return false
	}
}

func splitSignature(raw []byte, from codecSpec, bom string) ([]byte, bool, bool, error) {
	if from.kind == kindUTF16 || from.kind == kindUTF16LE || from.kind == kindUTF16BE {
		if bytes.HasPrefix(raw, []byte{0xff, 0xfe, 0x00, 0x00}) || bytes.HasPrefix(raw, []byte{0x00, 0x00, 0xfe, 0xff}) {
			return nil, false, false, fmt.Errorf("utf-32 is not a supported encoding")
		}
	}
	switch from.kind {
	case kindUTF8:
		if bytes.HasPrefix(raw, []byte{0xef, 0xbb, 0xbf}) {
			if bom == "strip" || bom == "add" {
				raw = raw[3:]
			}
			return raw, true, false, nil
		}
		return raw, false, false, nil
	case kindUTF16:
		le := false
		switch {
		case bytes.HasPrefix(raw, []byte{0xff, 0xfe}):
			le = true
		case bytes.HasPrefix(raw, []byte{0xfe, 0xff}):
			le = false
		default:
			return nil, false, false, fmt.Errorf("utf-16 input requires a BOM; use utf-16le or utf-16be")
		}
		if bom == "strip" || bom == "add" {
			raw = raw[2:]
		}
		return raw, true, le, nil
	case kindUTF16LE, kindUTF16BE:
		le := from.kind == kindUTF16LE
		sig := []byte{0xfe, 0xff}
		if le {
			sig = []byte{0xff, 0xfe}
		}
		if bytes.HasPrefix(raw, sig) {
			if bom == "strip" || bom == "add" {
				raw = raw[2:]
			}
			return raw, true, le, nil
		}
		return raw, false, le, nil
	default:
		return raw, false, false, nil
	}
}

func decodeCodec(raw []byte, from codecSpec, le bool, invalid string) (string, int, error) {
	switch from.kind {
	case kindUTF8:
		return decodeUTF8(raw, invalid)
	case kindUTF16, kindUTF16LE, kindUTF16BE:
		return decodeUTF16(raw, le, invalid)
	case kindASCII:
		return decodeASCII(raw, invalid)
	case kindCharmap:
		return decodeCharmap(from.cmap, raw, invalid)
	default:
		return "", 0, fmt.Errorf("unsupported encoding %q", from.id)
	}
}

func writeInvalid(b *strings.Builder, invalid string, at int) error {
	if invalid == "error" {
		return fmt.Errorf("invalid byte at offset %d", at)
	}
	if invalid == "replace" {
		b.WriteRune('\uFFFD')
	}
	return nil
}

func decodeUTF8(raw []byte, invalid string) (string, int, error) {
	var b strings.Builder
	n := 0
	for i := 0; i < len(raw); {
		r, size := utf8.DecodeRune(raw[i:])
		if r == utf8.RuneError && size == 1 {
			n++
			if err := writeInvalid(&b, invalid, i); err != nil {
				return "", 0, err
			}
			i++
			continue
		}
		b.WriteRune(r)
		i += size
	}
	return b.String(), n, nil
}

func decodeASCII(raw []byte, invalid string) (string, int, error) {
	var b strings.Builder
	n := 0
	for i, c := range raw {
		if c > 0x7f {
			n++
			if err := writeInvalid(&b, invalid, i); err != nil {
				return "", 0, err
			}
			continue
		}
		b.WriteByte(c)
	}
	return b.String(), n, nil
}

func decodeCharmap(cmap *charmap.Charmap, raw []byte, invalid string) (string, int, error) {
	var b strings.Builder
	n := 0
	for i, c := range raw {
		r := cmap.DecodeByte(c)
		if r == '\uFFFD' {
			n++
			if err := writeInvalid(&b, invalid, i); err != nil {
				return "", 0, err
			}
			continue
		}
		b.WriteRune(r)
	}
	return b.String(), n, nil
}

func decodeUTF16(raw []byte, le bool, invalid string) (string, int, error) {
	var b strings.Builder
	n := 0
	i := 0
	for i+1 < len(raw) {
		u := utf16Unit(raw[i:], le)
		if isHighSurrogate(u) {
			if i+3 >= len(raw) {
				n++
				if invalid == "error" {
					return "", 0, fmt.Errorf("invalid byte at offset %d", i)
				}
				if invalid == "replace" {
					b.WriteRune('\uFFFD')
				}
				i += 2
				continue
			}
			u2 := utf16Unit(raw[i+2:], le)
			if !isLowSurrogate(u2) {
				n++
				if invalid == "error" {
					return "", 0, fmt.Errorf("invalid byte at offset %d", i)
				}
				if invalid == "replace" {
					b.WriteRune('\uFFFD')
				}
				i += 2
				continue
			}
			b.WriteRune(utf16.DecodeRune(rune(u), rune(u2)))
			i += 4
			continue
		}
		if isLowSurrogate(u) {
			n++
			if invalid == "error" {
				return "", 0, fmt.Errorf("invalid byte at offset %d", i)
			}
			if invalid == "replace" {
				b.WriteRune('\uFFFD')
			}
			i += 2
			continue
		}
		b.WriteRune(rune(u))
		i += 2
	}
	if i < len(raw) {
		n++
		if invalid == "error" {
			return "", 0, fmt.Errorf("invalid byte at offset %d", i)
		}
		if invalid == "replace" {
			b.WriteRune('\uFFFD')
		}
	}
	return b.String(), n, nil
}

func utf16Unit(b []byte, le bool) uint16 {
	if le {
		return uint16(b[0]) | uint16(b[1])<<8
	}
	return uint16(b[0])<<8 | uint16(b[1])
}

func isHighSurrogate(u uint16) bool { return u >= 0xD800 && u <= 0xDBFF }
func isLowSurrogate(u uint16) bool  { return u >= 0xDC00 && u <= 0xDFFF }

func applyNewlines(s, policy string) (string, error) {
	switch policy {
	case "keep":
		return s, nil
	case "lf":
		s = strings.ReplaceAll(s, "\r\n", "\n")
		return strings.ReplaceAll(s, "\r", "\n"), nil
	case "crlf":
		s = strings.ReplaceAll(s, "\r\n", "\n")
		s = strings.ReplaceAll(s, "\r", "\n")
		return strings.ReplaceAll(s, "\n", "\r\n"), nil
	case "cr":
		s = strings.ReplaceAll(s, "\r\n", "\r")
		return strings.ReplaceAll(s, "\n", "\r"), nil
	default:
		return "", fmt.Errorf("unsupported --newline %q (keep|lf|crlf|cr)", policy)
	}
}

func encodeCodec(s string, to codecSpec, invalid string) ([]byte, int, error) {
	switch to.kind {
	case kindUTF8:
		return []byte(s), 0, nil
	case kindUTF16:
		return encodeUTF16(s, false), 0, nil
	case kindUTF16LE:
		return encodeUTF16(s, true), 0, nil
	case kindUTF16BE:
		return encodeUTF16(s, false), 0, nil
	case kindASCII:
		return encodeASCII(s, invalid)
	case kindCharmap:
		return encodeCharmap(to, s, invalid)
	default:
		return nil, 0, fmt.Errorf("unsupported encoding %q", to.id)
	}
}

func encodeUTF16(s string, le bool) []byte {
	out := make([]byte, 0, len(s)*2)
	for _, r := range s {
		if r > 0xFFFF {
			a, b := utf16.EncodeRune(r)
			out = appendUnit(out, uint16(a), le)
			out = appendUnit(out, uint16(b), le)
			continue
		}
		out = appendUnit(out, uint16(r), le)
	}
	return out
}

func appendUnit(dst []byte, u uint16, le bool) []byte {
	if le {
		return append(dst, byte(u), byte(u>>8))
	}
	return append(dst, byte(u>>8), byte(u))
}

func encodeASCII(s, invalid string) ([]byte, int, error) {
	out := make([]byte, 0, len(s))
	n := 0
	for _, r := range s {
		if r > 0x7f {
			n++
			if invalid == "error" {
				return nil, 0, fmt.Errorf("cannot encode U+%04X as ascii", r)
			}
			if invalid == "replace" {
				out = append(out, '?')
			}
			continue
		}
		out = append(out, byte(r))
	}
	return out, n, nil
}

func encodeCharmap(to codecSpec, s, invalid string) ([]byte, int, error) {
	enc := to.cmap.NewEncoder()
	if invalid == "error" {
		got, err := enc.Bytes([]byte(s))
		if err == nil {
			return got, 0, nil
		}
		for _, r := range s {
			if _, oneErr := to.cmap.NewEncoder().Bytes([]byte(string(r))); oneErr != nil {
				return nil, 0, fmt.Errorf("cannot encode U+%04X as %s", r, to.id)
			}
		}
		return nil, 0, fmt.Errorf("cannot encode text as %s", to.id)
	}
	out := make([]byte, 0, len(s))
	n := 0
	for _, r := range s {
		got, err := to.cmap.NewEncoder().Bytes([]byte(string(r)))
		if err != nil {
			n++
			if invalid == "replace" {
				out = append(out, '?')
			}
			continue
		}
		out = append(out, got...)
	}
	return out, n, nil
}

func applyOutputBOM(data []byte, to codecSpec, bom string) ([]byte, error) {
	var sig []byte
	switch to.kind {
	case kindUTF8:
		sig = []byte{0xef, 0xbb, 0xbf}
	case kindUTF16LE:
		sig = []byte{0xff, 0xfe}
	case kindUTF16, kindUTF16BE:
		sig = []byte{0xfe, 0xff}
	default:
		if bom == "add" {
			return nil, fmt.Errorf("--bom add is not valid for %s", to.id)
		}
		return data, nil
	}
	has := bytes.HasPrefix(data, sig)
	switch bom {
	case "strip":
		if has {
			return data[len(sig):], nil
		}
		return data, nil
	case "add":
		if has {
			return data, nil
		}
		out := make([]byte, 0, len(sig)+len(data))
		out = append(out, sig...)
		return append(out, data...), nil
	default:
		return data, nil
	}
}

func hasBOM(data []byte, kind codecKind) bool {
	switch kind {
	case kindUTF8:
		return bytes.HasPrefix(data, []byte{0xef, 0xbb, 0xbf})
	case kindUTF16LE:
		return bytes.HasPrefix(data, []byte{0xff, 0xfe})
	case kindUTF16, kindUTF16BE:
		return bytes.HasPrefix(data, []byte{0xfe, 0xff})
	default:
		return false
	}
}

func emitTranscoded(in registry.Input, data []byte, to codecSpec, meta map[string]any) (registry.Output, error) {
	textual := (to.kind == kindUTF8 || to.kind == kindASCII) && utf8.Valid(data)
	if textual && toolutil.Flag(in, "out", "") == "" {
		meta["bytes"] = len(data)
		return registry.Output{Stdout: string(data), ContentType: "text/plain", Meta: meta}, nil
	}
	ct := "text/plain"
	if !textual {
		ct = "application/octet-stream"
	}
	return toolutil.EmitBytes(in, data, ct, meta)
}
