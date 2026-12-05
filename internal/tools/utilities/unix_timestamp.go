package utilities

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func unixTimestamp(ctx context.Context, in registry.Input) (registry.Output, error) {
	now := time.Now().UTC()
	if len(in.Args) > 0 || (in.Stdin != nil) {
		s, err := toolutil.ReadText(in)
		if err == nil && strings.TrimSpace(s) != "" {
			s = strings.TrimSpace(s)
			if sec, err := strconv.ParseInt(s, 10, 64); err == nil {
				t := time.Unix(sec, 0).UTC()
				out := fmt.Sprintf("unix: %d\nutc: %s\nlocal: %s\n", sec, t.Format(time.RFC3339), time.Unix(sec, 0).Format(time.RFC3339))
				return registry.Output{Stdout: out, ContentType: "text/plain", Meta: map[string]any{"unix": sec}}, nil
			}
			t, err := time.Parse(time.RFC3339, s)
			if err != nil {
				t, err = time.Parse("2006-01-02 15:04:05", s)
			}
			if err != nil {
				return registry.Output{}, fmt.Errorf("parse timestamp: %w", err)
			}
			sec := t.Unix()
			out := fmt.Sprintf("unix: %d\nutc: %s\n", sec, t.UTC().Format(time.RFC3339))
			return registry.Output{Stdout: out, ContentType: "text/plain", Meta: map[string]any{"unix": sec}}, nil
		}
	}
	sec := now.Unix()
	out := fmt.Sprintf("unix: %d\nutc: %s\n", sec, now.Format(time.RFC3339))
	return registry.Output{Stdout: out, ContentType: "text/plain", Meta: map[string]any{"unix": sec}}, nil
}
