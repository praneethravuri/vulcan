package pdf

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func pdfToText(ctx context.Context, in registry.Input) (registry.Output, error) {
	text, err := extractPDFText(ctx, in)
	if err != nil {
		return registry.Output{}, err
	}
	meta := map[string]any{"pages": text.pageCount}
	if text.path != "" {
		meta["path"] = text.path
	}
	return registry.Output{Stdout: text.content, ContentType: "text/plain", Meta: meta}, nil
}

type extractedPDFText struct {
	content   string
	pageCount int
	path      string
}

func extractPDFText(ctx context.Context, in registry.Input) (extractedPDFText, error) {
	path := toolutil.Flag(in, "in", "")
	if path == "" && len(in.Args) > 0 {
		path = in.Args[0]
	}

	var input io.Reader
	if path != "" {
		f, err := os.Open(path)
		if err != nil {
			return extractedPDFText{}, fmt.Errorf("open PDF %q: %w", path, err)
		}
		defer f.Close()
		input = f
	} else {
		raw, err := toolutil.ReadBytes(in)
		if err != nil {
			return extractedPDFText{}, err
		}
		input = bytes.NewReader(raw)
	}

	cmd := exec.CommandContext(ctx, "pdftotext", "-enc", "UTF-8", "-eol", "unix", "-", "-")
	cmd.Stdin = input
	raw, err := cmd.Output()
	if err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return extractedPDFText{}, fmt.Errorf("PDF text extraction requires pdftotext (install Poppler)")
		}
		if ctx.Err() != nil {
			return extractedPDFText{}, ctx.Err()
		}
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return extractedPDFText{}, fmt.Errorf("pdftotext: %w: %s", err, strings.TrimSpace(string(exitErr.Stderr)))
		}
		return extractedPDFText{}, fmt.Errorf("pdftotext: %w", err)
	}

	// Poppler terminates each page with a form feed, including blank pages.
	var pages []string
	if len(raw) > 0 {
		pages = strings.Split(strings.TrimSuffix(string(raw), "\f"), "\f")
		for i := range pages {
			pages[i] = strings.TrimRight(pages[i], "\n")
		}
	}
	out := strings.Join(pages, "\n")
	if out != "" && !strings.HasSuffix(out, "\n") {
		out += "\n"
	}
	return extractedPDFText{content: out, pageCount: len(pages), path: path}, nil
}
