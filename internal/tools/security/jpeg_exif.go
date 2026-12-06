package security

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func exifViewer(ctx context.Context, in registry.Input) (registry.Output, error) {
	b, err := toolutil.ReadBytes(in)
	if err != nil {
		return registry.Output{}, err
	}
	tags, err := readJPEGExif(b)
	if err != nil {
		return registry.Output{}, err
	}
	raw, err := json.MarshalIndent(tags, "", "  ")
	if err != nil {
		return registry.Output{}, err
	}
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
