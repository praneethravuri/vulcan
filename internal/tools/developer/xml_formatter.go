package developer

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func xmlFormatter(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	s = strings.TrimSpace(s)
	if s == "" {
		return registry.Output{}, fmt.Errorf("empty input")
	}
	dec := xml.NewDecoder(strings.NewReader(s))
	var buf bytes.Buffer
	enc := xml.NewEncoder(&buf)
	enc.Indent("", "  ")
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return registry.Output{}, fmt.Errorf("invalid xml: %w", err)
		}
		if err := enc.EncodeToken(tok); err != nil {
			return registry.Output{}, fmt.Errorf("format xml: %w", err)
		}
	}
	if err := enc.Flush(); err != nil {
		return registry.Output{}, fmt.Errorf("format xml: %w", err)
	}
	out := buf.String()
	if !strings.HasSuffix(out, "\n") {
		out += "\n"
	}
	return registry.Output{Stdout: out, ContentType: "application/xml"}, nil
}
