package pdf

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

var hexStringRe = regexp.MustCompile(`<[0-9A-Fa-f]+>`)

func pdfToText(ctx context.Context, in registry.Input) (registry.Output, error) {
	inPath := toolutil.Flag(in, "in", "")
	var rs io.ReadSeeker
	cleanup := func() {}
	if inPath != "" {
		f, err := os.Open(inPath)
		if err != nil {
			return registry.Output{}, fmt.Errorf("open --in: %w", err)
		}
		cleanup = func() { _ = f.Close() }
		rs = f
	} else if len(in.Args) > 0 {
		f, err := os.Open(in.Args[0])
		if err != nil {
			return registry.Output{}, fmt.Errorf("open %s: %w", in.Args[0], err)
		}
		cleanup = func() { _ = f.Close() }
		rs = f
		inPath = in.Args[0]
	} else {
		raw, err := toolutil.ReadBytes(in)
		if err != nil {
			return registry.Output{}, err
		}
		rs = bytes.NewReader(raw)
	}
	defer cleanup()

	var pages []string
	err := api.ExtractContent(ctx, rs, nil, func(r io.Reader, pageNr int) error {
		body, err := io.ReadAll(r)
		if err != nil {
			return err
		}
		text := extractStringsFromContent(body)
		pages = append(pages, text)
		return nil
	}, nil)
	if err != nil {
		return registry.Output{}, fmt.Errorf("pdf-to-text: %w", err)
	}
	out := strings.Join(pages, "\n")
	if out != "" && !strings.HasSuffix(out, "\n") {
		out += "\n"
	}
	meta := map[string]any{
		"pages": len(pages),
		"limit": "content-stream literal/hex strings only; not a full Unicode text extract",
	}
	if inPath != "" {
		meta["path"] = inPath
	}
	return registry.Output{
		Stdout:      out,
		ContentType: "text/plain",
		Meta:        meta,
	}, nil
}

func extractStringsFromContent(body []byte) string {
	parts := make([]string, 0)
	for i := 0; i < len(body); i++ {
		if body[i] == '(' {
			end := findPDFLiteralEnd(body, i)
			if end < 0 {
				continue
			}
			s, ok := decodePDFLiteral(body[i : end+1])
			if ok && s != "" {
				parts = append(parts, s)
			}
			i = end
			continue
		}
		if body[i] == '<' && i+1 < len(body) && isPDFHexDigit(body[i+1]) {
			if m := hexStringRe.Find(body[i:]); m != nil && bytes.HasPrefix(body[i:], m) {
				s, ok := decodePDFHex(m)
				if ok && s != "" {
					parts = append(parts, s)
				}
				i += len(m) - 1
			}
		}
	}
	return strings.Join(parts, " ")
}

func findPDFLiteralEnd(body []byte, start int) int {
	depth := 0
	for i := start; i < len(body); i++ {
		switch body[i] {
		case '\\':
			if i+1 < len(body) {
				i++
			}
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func isPDFHexDigit(b byte) bool {
	return (b >= '0' && b <= '9') || (b >= 'A' && b <= 'F') || (b >= 'a' && b <= 'f')
}

func decodePDFLiteral(raw []byte) (string, bool) {
	if len(raw) < 2 || raw[0] != '(' || raw[len(raw)-1] != ')' {
		return "", false
	}
	inner := raw[1 : len(raw)-1]
	var b strings.Builder
	for i := 0; i < len(inner); i++ {
		if inner[i] == '\\' && i+1 < len(inner) {
			i++
			switch inner[i] {
			case 'n':
				b.WriteByte('\n')
			case 'r':
				b.WriteByte('\r')
			case 't':
				b.WriteByte('\t')
			case 'b':
				b.WriteByte('\b')
			case 'f':
				b.WriteByte('\f')
			case '(', ')', '\\':
				b.WriteByte(inner[i])
			case '\n', '\r':
			default:
				if inner[i] >= '0' && inner[i] <= '7' {
					oct := string(inner[i])
					for j := 0; j < 2 && i+1 < len(inner) && inner[i+1] >= '0' && inner[i+1] <= '7'; j++ {
						i++
						oct += string(inner[i])
					}
					v, err := strconv.ParseUint(oct, 8, 8)
					if err != nil {
						return "", false
					}
					b.WriteByte(byte(v))
				} else {
					b.WriteByte(inner[i])
				}
			}
			continue
		}
		b.WriteByte(inner[i])
	}
	return b.String(), true
}

func decodePDFHex(raw []byte) (string, bool) {
	if len(raw) < 2 || raw[0] != '<' || raw[len(raw)-1] != '>' {
		return "", false
	}
	hex := string(raw[1 : len(raw)-1])
	if len(hex)%2 == 1 {
		hex += "0"
	}
	out := make([]byte, 0, len(hex)/2)
	for i := 0; i < len(hex); i += 2 {
		v, err := strconv.ParseUint(hex[i:i+2], 16, 8)
		if err != nil {
			return "", false
		}
		out = append(out, byte(v))
	}
	return string(out), true
}
