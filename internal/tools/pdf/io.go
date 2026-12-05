package pdf

import (
	"fmt"
	"os"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func inputPDFPaths(in registry.Input) ([]string, error) {
	paths := make([]string, 0, len(in.Args)+1)
	if p := toolutil.Flag(in, "in", ""); p != "" {
		paths = append(paths, p)
	}
	paths = append(paths, in.Args...)
	if len(paths) == 0 {
		return nil, fmt.Errorf("no input PDF paths: provide args or --in")
	}
	for _, p := range paths {
		if st, err := os.Stat(p); err != nil {
			return nil, fmt.Errorf("stat %s: %w", p, err)
		} else if st.IsDir() {
			return nil, fmt.Errorf("%s is a directory", p)
		}
	}
	return paths, nil
}

func requireOutDir(in registry.Input) (string, error) {
	outDir := toolutil.Flag(in, "out", "")
	if outDir == "" {
		return "", fmt.Errorf("--out directory is required")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return "", fmt.Errorf("mkdir --out: %w", err)
	}
	return outDir, nil
}
