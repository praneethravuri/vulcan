package developer

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func httpStatus(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	s = strings.TrimSpace(s)
	if s == "" {
		return registry.Output{}, fmt.Errorf("empty input")
	}

	if code, err := strconv.Atoi(s); err == nil {
		text := http.StatusText(code)
		if text == "" {
			return registry.Output{}, fmt.Errorf("unknown status code %d", code)
		}
		return registry.Output{
			Stdout:      fmt.Sprintf("%d %s\n", code, text),
			ContentType: "text/plain",
			Meta:        map[string]any{"code": code, "text": text},
		}, nil
	}

	needle := strings.ToLower(s)
	for code := 100; code <= 599; code++ {
		text := http.StatusText(code)
		if text == "" {
			continue
		}
		if strings.ToLower(text) == needle {
			return registry.Output{
				Stdout:      fmt.Sprintf("%d %s\n", code, text),
				ContentType: "text/plain",
				Meta:        map[string]any{"code": code, "text": text},
			}, nil
		}
	}
	for code := 100; code <= 599; code++ {
		text := http.StatusText(code)
		if text == "" {
			continue
		}
		if strings.Contains(strings.ToLower(text), needle) {
			return registry.Output{
				Stdout:      fmt.Sprintf("%d %s\n", code, text),
				ContentType: "text/plain",
				Meta:        map[string]any{"code": code, "text": text},
			}, nil
		}
	}
	return registry.Output{}, fmt.Errorf("unknown status %q", s)
}
