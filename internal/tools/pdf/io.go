package pdf

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func inputFilePaths(in registry.Input, emptyMsg string) ([]string, error) {
	paths := make([]string, 0, len(in.Args)+1)
	if p := toolutil.Flag(in, "in", ""); p != "" {
		paths = append(paths, p)
	}
	paths = append(paths, in.Args...)
	if len(paths) == 0 {
		return nil, fmt.Errorf("%s", emptyMsg)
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

func inputPDFPaths(in registry.Input) ([]string, error) {
	return inputFilePaths(in, "no input PDF paths: provide args or --in")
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

func withInPDF(in registry.Input, fn func(path string) (registry.Output, error)) (registry.Output, error) {
	path := toolutil.Flag(in, "in", "")
	if path == "" && len(in.Args) > 0 {
		path = in.Args[0]
	}
	if path == "" {
		return registry.Output{}, fmt.Errorf("--in is required")
	}
	return fn(path)
}

func emitPDFFile(in registry.Input, path string, meta map[string]any) (registry.Output, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return registry.Output{}, err
	}
	if meta == nil {
		meta = map[string]any{}
	}
	return toolutil.EmitBytes(in, raw, "application/pdf", meta)
}

type outTarget struct {
	path string
	tmp  string
}

func ensureOut(in registry.Input) outTarget {
	out := toolutil.Flag(in, "out", "")
	if out != "" {
		return outTarget{path: out}
	}
	dir, err := os.MkdirTemp("", "vu-pdf-*")
	if err != nil {
		return outTarget{path: "out.pdf"}
	}
	return outTarget{path: filepath.Join(dir, "out.pdf"), tmp: dir}
}

func cleanupOut(out outTarget) {
	if out.tmp != "" {
		_ = os.RemoveAll(out.tmp)
	}
}
