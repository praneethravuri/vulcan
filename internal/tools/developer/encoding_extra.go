package developer

import (
	"context"
	"encoding/base32"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func base32Encoder(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	mode := strings.ToLower(toolutil.Flag(in, "mode", "encode"))
	switch mode {
	case "encode":
		out := base32.StdEncoding.EncodeToString([]byte(s))
		return registry.Output{Stdout: out + "\n", ContentType: "text/plain"}, nil
	case "decode":
		b, err := base32.StdEncoding.DecodeString(strings.TrimSpace(s))
		if err != nil {
			return registry.Output{}, err
		}
		return registry.Output{Stdout: string(b), ContentType: "text/plain"}, nil
	default:
		return registry.Output{}, fmt.Errorf("--mode must be encode or decode")
	}
}

func hexEncoder(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	return registry.Output{Stdout: hex.EncodeToString([]byte(s)) + "\n", ContentType: "text/plain"}, nil
}

func hexDecoder(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	b, err := hex.DecodeString(strings.TrimSpace(strings.ReplaceAll(s, " ", "")))
	if err != nil {
		return registry.Output{}, err
	}
	return registry.Output{Stdout: string(b), ContentType: "text/plain"}, nil
}

func hexViewer(ctx context.Context, in registry.Input) (registry.Output, error) {
	b, err := toolutil.ReadBytes(in)
	if err != nil {
		s, err2 := toolutil.ReadText(in)
		if err2 != nil {
			return registry.Output{}, err
		}
		b = []byte(s)
	}
	var out strings.Builder
	for i := 0; i < len(b); i += 16 {
		end := i + 16
		if end > len(b) {
			end = len(b)
		}
		chunk := b[i:end]
		fmt.Fprintf(&out, "%08x  ", i)
		for j := 0; j < 16; j++ {
			if j < len(chunk) {
				fmt.Fprintf(&out, "%02x ", chunk[j])
			} else {
				out.WriteString("   ")
			}
			if j == 7 {
				out.WriteByte(' ')
			}
		}
		out.WriteString(" |")
		for _, c := range chunk {
			if c >= 32 && c < 127 {
				out.WriteByte(c)
			} else {
				out.WriteByte('.')
			}
		}
		out.WriteString("|\n")
	}
	return registry.Output{Stdout: out.String(), ContentType: "text/plain"}, nil
}

func rot13(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z':
			b.WriteRune('a' + (r-'a'+13)%26)
		case r >= 'A' && r <= 'Z':
			b.WriteRune('A' + (r-'A'+13)%26)
		default:
			b.WriteRune(r)
		}
	}
	return registry.Output{Stdout: b.String(), ContentType: "text/plain"}, nil
}

func asciiConverter(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	mode := strings.ToLower(toolutil.Flag(in, "mode", "to-codes"))
	switch mode {
	case "to-codes", "encode":
		var parts []string
		for _, r := range s {
			parts = append(parts, strconv.Itoa(int(r)))
		}
		return registry.Output{Stdout: strings.Join(parts, " ") + "\n", ContentType: "text/plain"}, nil
	case "from-codes", "decode":
		var b strings.Builder
		for _, p := range strings.Fields(s) {
			n, err := strconv.Atoi(p)
			if err != nil {
				return registry.Output{}, err
			}
			if n < 0 || n > unicode.MaxRune {
				return registry.Output{}, fmt.Errorf("code point out of range: %d", n)
			}
			b.WriteRune(rune(n))
		}
		return registry.Output{Stdout: b.String(), ContentType: "text/plain"}, nil
	default:
		return registry.Output{}, fmt.Errorf("unsupported --mode")
	}
}

func binaryConverter(ctx context.Context, in registry.Input) (registry.Output, error) {
	return baseConvert(in, 2)
}
func octalConverter(ctx context.Context, in registry.Input) (registry.Output, error) {
	return baseConvert(in, 8)
}
func numberBaseConverter(ctx context.Context, in registry.Input) (registry.Output, error) {
	from, err := strconv.Atoi(toolutil.Flag(in, "from", "10"))
	if err != nil {
		return registry.Output{}, err
	}
	to, err := strconv.Atoi(toolutil.Flag(in, "to", "16"))
	if err != nil {
		return registry.Output{}, err
	}
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	n, err := strconv.ParseInt(strings.TrimSpace(s), from, 64)
	if err != nil {
		return registry.Output{}, err
	}
	return registry.Output{Stdout: strconv.FormatInt(n, to) + "\n", ContentType: "text/plain", Meta: map[string]any{"from": from, "to": to, "value": n}}, nil
}

func baseConvert(in registry.Input, to int) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	mode := strings.ToLower(toolutil.Flag(in, "mode", "encode"))
	if mode == "decode" || mode == "from" {
		n, err := strconv.ParseInt(strings.ReplaceAll(strings.TrimSpace(s), " ", ""), to, 64)
		if err != nil {
			return registry.Output{}, err
		}
		return registry.Output{Stdout: strconv.FormatInt(n, 10) + "\n", ContentType: "text/plain"}, nil
	}
	n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil {
		return registry.Output{}, err
	}
	return registry.Output{Stdout: strconv.FormatInt(n, to) + "\n", ContentType: "text/plain"}, nil
}

func codePointConverter(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	mode := strings.ToLower(toolutil.Flag(in, "mode", "to"))
	if mode == "from" {
		var b strings.Builder
		for _, p := range strings.Fields(s) {
			p = strings.TrimPrefix(strings.ToLower(p), "u+")
			n, err := strconv.ParseInt(p, 16, 32)
			if err != nil {
				return registry.Output{}, err
			}
			b.WriteRune(rune(n))
		}
		return registry.Output{Stdout: b.String(), ContentType: "text/plain"}, nil
	}
	var parts []string
	for _, r := range s {
		parts = append(parts, fmt.Sprintf("U+%04X", r))
	}
	return registry.Output{Stdout: strings.Join(parts, " ") + "\n", ContentType: "text/plain"}, nil
}

func unicodeInspector(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	var b strings.Builder
	for _, r := range s {
		fmt.Fprintf(&b, "U+%04X\t%c\t%d bytes\n", r, r, utf8.RuneLen(r))
	}
	return registry.Output{Stdout: b.String(), ContentType: "text/plain"}, nil
}

func unicodeConverter(ctx context.Context, in registry.Input) (registry.Output, error) {
	return codePointConverter(ctx, in)
}

func asciiTable(ctx context.Context, in registry.Input) (registry.Output, error) {
	var b strings.Builder
	b.WriteString("Dec\tHex\tChar\n")
	for i := 0; i < 128; i++ {
		ch := "."
		if i >= 32 && i < 127 {
			ch = string(rune(i))
		}
		fmt.Fprintf(&b, "%3d\t%02X\t%s\n", i, i, ch)
	}
	return registry.Output{Stdout: b.String(), ContentType: "text/plain"}, nil
}
