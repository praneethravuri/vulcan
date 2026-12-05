package developer

import (
	"context"
	"crypto/rand"
	"fmt"
	"strconv"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func uuidGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	version := 4
	if v := toolutil.Flag(in, "version", "4"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return registry.Output{}, fmt.Errorf("invalid --version %q", v)
		}
		if n != 4 {
			return registry.Output{}, fmt.Errorf("unsupported uuid version %d (only 4)", n)
		}
		version = n
	}
	_ = version
	count := 1
	if v := toolutil.Flag(in, "count", "1"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return registry.Output{}, fmt.Errorf("invalid --count %q", v)
		}
		if n < 1 {
			return registry.Output{}, fmt.Errorf("--count must be >= 1")
		}
		count = n
	}
	var lines []string
	for i := 0; i < count; i++ {
		id, err := newUUIDv4()
		if err != nil {
			return registry.Output{}, err
		}
		lines = append(lines, id)
	}
	return registry.Output{Stdout: strings.Join(lines, "\n") + "\n", ContentType: "text/plain"}, nil
}

func newUUIDv4() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:]), nil
}
