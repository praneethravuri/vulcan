package files

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"math"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

const defaultGzipDecodeLimit int64 = 32 << 20

func gzipTool(ctx context.Context, in registry.Input) (registry.Output, error) {
	raw, path, err := readInputBytes(in)
	if err != nil {
		return registry.Output{}, err
	}
	mode, err := parseGzipMode(toolutil.Flag(in, "mode", "compress"))
	if err != nil {
		return registry.Output{}, err
	}
	var data []byte
	contentType := "application/gzip"
	if mode == "compress" {
		data, err = gzipCompress(raw, path)
	} else {
		var limit int64
		limit, err = gzipDecodeLimit(toolutil.Flag(in, "limit", ""))
		if err != nil {
			return registry.Output{}, err
		}
		data, err = gzipDecompress(raw, limit)
		contentType = "application/octet-stream"
	}
	if err != nil {
		return registry.Output{}, err
	}
	return toolutil.EmitBytes(in, data, contentType, map[string]any{"mode": mode})
}

func parseGzipMode(raw string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "compress", "encode":
		return "compress", nil
	case "decompress", "decode":
		return "decompress", nil
	default:
		return "", fmt.Errorf("unsupported mode %q (compress|decompress)", raw)
	}
}

func gzipDecodeLimit(raw string) (int64, error) {
	text := strings.TrimSpace(raw)
	if text == "" {
		return defaultGzipDecodeLimit, nil
	}
	n, err := strconv.ParseInt(text, 10, 64)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("invalid limit %q", raw)
	}
	return n, nil
}

func gzipCompress(raw []byte, path string) ([]byte, error) {
	var buf bytes.Buffer
	w := gzip.NewWriter(&buf)
	w.ModTime = time.Time{}
	if path != "" {
		w.Name = filepath.Base(path)
	}
	if _, err := w.Write(raw); err != nil {
		_ = w.Close()
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func gzipDecompress(raw []byte, limit int64) ([]byte, error) {
	zr, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("open gzip: %w", err)
	}
	defer zr.Close()
	toRead := limit + 1
	if limit == math.MaxInt64 {
		toRead = limit
	}
	out, err := io.ReadAll(io.LimitReader(zr, toRead))
	if err != nil {
		return nil, fmt.Errorf("decompress gzip: %w", err)
	}
	if int64(len(out)) > limit {
		return nil, fmt.Errorf("decompressed size exceeds limit %d", limit)
	}
	return out, nil
}
