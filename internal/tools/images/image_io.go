package images

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"os"
	"strconv"
	"strings"

	_ "golang.org/x/image/bmp"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func loadImage(in registry.Input) (image.Image, string, error) {
	raw, err := toolutil.ReadBytes(in)
	if err != nil {
		return nil, "", err
	}
	img, format, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, "", fmt.Errorf("decode image: %w", err)
	}
	return img, format, nil
}

func emitImage(in registry.Input, img image.Image, format string, meta map[string]any) (registry.Output, error) {
	format = normalizeFormat(format)
	data, ct, err := encodeImage(img, format, 90)
	if err != nil {
		return registry.Output{}, err
	}
	return emitBytes(in, data, ct, meta)
}

func emitBytes(in registry.Input, data []byte, contentType string, meta map[string]any) (registry.Output, error) {
	if meta == nil {
		meta = map[string]any{}
	}
	if outPath := toolutil.Flag(in, "out", ""); outPath != "" {
		if err := os.WriteFile(outPath, data, 0o644); err != nil {
			return registry.Output{}, fmt.Errorf("write --out: %w", err)
		}
		meta["path"] = outPath
		meta["bytes"] = len(data)
		return registry.Output{ContentType: contentType, Meta: meta}, nil
	}
	meta["encoding"] = "base64"
	meta["bytes"] = len(data)
	return registry.Output{
		Stdout:      base64.StdEncoding.EncodeToString(data) + "\n",
		ContentType: contentType,
		Meta:        meta,
	}, nil
}

func encodeImage(img image.Image, format string, quality int) ([]byte, string, error) {
	var buf bytes.Buffer
	switch format {
	case "jpeg":
		if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality}); err != nil {
			return nil, "", err
		}
		return buf.Bytes(), "image/jpeg", nil
	case "gif":
		if err := gif.Encode(&buf, img, nil); err != nil {
			return nil, "", err
		}
		return buf.Bytes(), "image/gif", nil
	default:
		if err := png.Encode(&buf, img); err != nil {
			return nil, "", err
		}
		return buf.Bytes(), "image/png", nil
	}
}

func normalizeFormat(format string) string {
	switch strings.ToLower(format) {
	case "jpg", "jpeg":
		return "jpeg"
	case "gif":
		return "gif"
	default:
		return "png"
	}
}

func atoiFlag(in registry.Input, key string, def int) (int, error) {
	v := toolutil.Flag(in, key, "")
	if v == "" {
		return def, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("invalid --%s %q", key, v)
	}
	return n, nil
}

func atoiRequired(in registry.Input, key string) (int, error) {
	v := toolutil.Flag(in, key, "")
	if v == "" {
		return 0, fmt.Errorf("--%s is required", key)
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 {
		return 0, fmt.Errorf("invalid --%s %q", key, v)
	}
	return n, nil
}
