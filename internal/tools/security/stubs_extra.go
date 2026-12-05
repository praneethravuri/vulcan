package security

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func randomBase64(ctx context.Context, in registry.Input) (registry.Output, error) {
	n := 32
	if v := toolutil.Flag(in, "length", ""); v != "" {
		parsed, err := strconv.Atoi(v)
		if err != nil || parsed < 1 {
			return registry.Output{}, fmt.Errorf("invalid --length")
		}
		n = parsed
	}
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return registry.Output{}, err
	}
	return registry.Output{Stdout: base64.StdEncoding.EncodeToString(b) + "\n", ContentType: "text/plain"}, nil
}

func randomHex(ctx context.Context, in registry.Input) (registry.Output, error) {
	n := 16
	if v := toolutil.Flag(in, "length", ""); v != "" {
		parsed, err := strconv.Atoi(v)
		if err != nil || parsed < 1 {
			return registry.Output{}, fmt.Errorf("invalid --length")
		}
		n = parsed
	}
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return registry.Output{}, err
	}
	return registry.Output{Stdout: hex.EncodeToString(b) + "\n", ContentType: "text/plain"}, nil
}

func jwtInspect(ctx context.Context, in registry.Input) (registry.Output, error) {
	return jwtDecoder(ctx, in)
}

func exifViewer(ctx context.Context, in registry.Input) (registry.Output, error) {
	b, err := toolutil.ReadBytes(in)
	if err != nil {
		return registry.Output{}, err
	}
	tags, err := readJPEGExif(b)
	if err != nil {
		return registry.Output{}, err
	}
	raw, _ := json.MarshalIndent(tags, "", "  ")
	return registry.Output{Stdout: string(raw) + "\n", ContentType: "application/json", Meta: map[string]any{"count": len(tags)}}, nil
}

func exifRemover(ctx context.Context, in registry.Input) (registry.Output, error) {
	b, err := toolutil.ReadBytes(in)
	if err != nil {
		return registry.Output{}, err
	}
	out, err := stripJPEGExif(b)
	if err != nil {
		return registry.Output{}, err
	}
	return toolutil.EmitBytes(in, out, "image/jpeg", map[string]any{"stripped": true})
}

func readJPEGExif(b []byte) (map[string]any, error) {
	if !bytes.HasPrefix(b, []byte{0xff, 0xd8}) {
		return map[string]any{"format": "unknown", "exif": false}, nil
	}
	i := 2
	for i+4 < len(b) {
		if b[i] != 0xff {
			break
		}
		marker := b[i+1]
		if marker == 0xd9 || marker == 0xda {
			break
		}
		size := int(b[i+2])<<8 | int(b[i+3])
		if size < 2 || i+2+size > len(b) {
			break
		}
		if marker == 0xe1 {
			seg := b[i+4 : i+2+size]
			if bytes.HasPrefix(seg, []byte("Exif\x00\x00")) {
				return map[string]any{"format": "jpeg", "exif": true, "exif_bytes": len(seg)}, nil
			}
		}
		i += 2 + size
	}
	return map[string]any{"format": "jpeg", "exif": false}, nil
}

func stripJPEGExif(b []byte) ([]byte, error) {
	if !bytes.HasPrefix(b, []byte{0xff, 0xd8}) {
		return nil, fmt.Errorf("not a JPEG")
	}
	var out bytes.Buffer
	out.Write([]byte{0xff, 0xd8})
	i := 2
	for i+4 <= len(b) {
		if b[i] != 0xff {
			out.Write(b[i:])
			break
		}
		marker := b[i+1]
		if marker == 0xda {
			out.Write(b[i:])
			break
		}
		if marker == 0xd9 {
			out.Write(b[i : i+2])
			break
		}
		size := int(b[i+2])<<8 | int(b[i+3])
		if size < 2 || i+2+size > len(b) {
			out.Write(b[i:])
			break
		}
		if marker != 0xe1 {
			out.Write(b[i : i+2+size])
		}
		i += 2 + size
	}
	return out.Bytes(), nil
}
