package images

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"image"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func imageOrient(ctx context.Context, in registry.Input) (registry.Output, error) {
	raw, err := toolutil.ReadBytes(in)
	if err != nil {
		return registry.Output{}, err
	}
	orient, exifPresent, err := readOrientation(raw)
	if err != nil {
		return registry.Output{}, err
	}
	if orient == 0 {
		orient = 1
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return registry.Output{}, fmt.Errorf("decode image: %w", err)
	}
	if orient == 1 {
		return toolutil.EmitBytes(in, raw, imageContentType(format), map[string]any{
			"orientation_in":  1,
			"orientation_out": 1,
			"width":           cfg.Width,
			"height":          cfg.Height,
			"exif":            exifPresent,
			"format":          format,
		})
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return registry.Output{}, fmt.Errorf("decode image: %w", err)
	}
	dst, err := applyOrientation(img, orient)
	if err != nil {
		return registry.Output{}, err
	}
	encoded, ct, err := encodeImage(dst, format, 95)
	if err != nil {
		return registry.Output{}, err
	}
	switch format {
	case "jpeg":
		encoded, err = spliceJPEGMeta(raw, encoded)
	case "png":
		encoded, err = splicePNGMeta(raw, encoded)
	}
	if err != nil {
		return registry.Output{}, err
	}
	b := dst.Bounds()
	return toolutil.EmitBytes(in, encoded, ct, map[string]any{
		"orientation_in":  orient,
		"orientation_out": 1,
		"width":           b.Dx(),
		"height":          b.Dy(),
		"exif":            true,
		"format":          format,
	})
}

func applyOrientation(img image.Image, orient int) (image.Image, error) {
	switch orient {
	case 1:
		return img, nil
	case 2:
		return flipHorizontal(img), nil
	case 3:
		return rotate180(img), nil
	case 4:
		return flipVertical(img), nil
	case 5:
		return transpose(img), nil
	case 6:
		return rotate90(img), nil
	case 7:
		return transverse(img), nil
	case 8:
		return rotate270(img), nil
	default:
		return nil, fmt.Errorf("unsupported EXIF orientation %d", orient)
	}
}

func imageContentType(format string) string {
	switch format {
	case "jpeg":
		return "image/jpeg"
	case "gif":
		return "image/gif"
	default:
		return "image/png"
	}
}

func readOrientation(raw []byte) (int, bool, error) {
	if jpegMagic(raw) {
		tiff, err := jpegEXIF(raw)
		if err != nil {
			return 0, false, err
		}
		if tiff == nil {
			return 1, false, nil
		}
		o, err := tiffOrientation(tiff)
		if err != nil {
			return 0, true, err
		}
		if o == 0 {
			return 1, true, nil
		}
		return o, true, nil
	}
	if pngMagic(raw) {
		tiff, err := pngEXIF(raw)
		if err != nil {
			return 0, false, err
		}
		if tiff == nil {
			return 1, false, nil
		}
		o, err := tiffOrientation(tiff)
		if err != nil {
			return 0, true, err
		}
		if o == 0 {
			return 1, true, nil
		}
		return o, true, nil
	}
	return 1, false, nil
}

func jpegMagic(raw []byte) bool {
	return len(raw) >= 2 && raw[0] == 0xff && raw[1] == 0xd8
}

func pngMagic(raw []byte) bool {
	return len(raw) >= 8 && string(raw[:8]) == "\x89PNG\r\n\x1a\n"
}

func jpegEXIF(raw []byte) ([]byte, error) {
	var tiff []byte
	err := forEachJPEGSegment(raw, func(marker byte, seg []byte) error {
		if tiff != nil || marker != 0xe1 || len(seg) < 10 {
			return nil
		}
		if bytes.HasPrefix(seg[4:], []byte("Exif\x00\x00")) {
			tiff = seg[10:]
		}
		return nil
	})
	return tiff, err
}

func forEachJPEGSegment(raw []byte, fn func(marker byte, seg []byte) error) error {
	if !jpegMagic(raw) {
		return fmt.Errorf("not a JPEG")
	}
	i := 2
	for i+4 <= len(raw) {
		if raw[i] != 0xff {
			return nil
		}
		marker := raw[i+1]
		if marker == 0xda || marker == 0xd9 {
			return nil
		}
		if marker == 0x00 || marker == 0x01 || (marker >= 0xd0 && marker <= 0xd7) {
			i += 2
			continue
		}
		size := int(raw[i+2])<<8 | int(raw[i+3])
		if size < 2 || i+2+size > len(raw) {
			return fmt.Errorf("truncated JPEG segment")
		}
		if err := fn(marker, raw[i:i+2+size]); err != nil {
			return err
		}
		i += 2 + size
	}
	return nil
}

func spliceJPEGMeta(original, encoded []byte) ([]byte, error) {
	var segs [][]byte
	err := forEachJPEGSegment(original, func(marker byte, seg []byte) error {
		if marker != 0xe1 && marker != 0xe2 {
			return nil
		}
		cp := append([]byte(nil), seg...)
		if marker == 0xe1 && len(cp) >= 10 && bytes.HasPrefix(cp[4:], []byte("Exif\x00\x00")) {
			if err := setIFD0Orientation(cp[10:]); err != nil {
				return err
			}
		}
		segs = append(segs, cp)
		return nil
	})
	if err != nil {
		return nil, err
	}
	if !jpegMagic(encoded) {
		return nil, fmt.Errorf("not a JPEG")
	}
	out := make([]byte, 0, len(encoded)+64)
	out = append(out, encoded[:2]...)
	for _, seg := range segs {
		out = append(out, seg...)
	}
	return append(out, encoded[2:]...), nil
}

func pngEXIF(raw []byte) ([]byte, error) {
	if !pngMagic(raw) {
		return nil, nil
	}
	i := 8
	for i+12 <= len(raw) {
		n := int(binary.BigEndian.Uint32(raw[i : i+4]))
		if i+12+n > len(raw) {
			return nil, fmt.Errorf("truncated PNG")
		}
		typ := string(raw[i+4 : i+8])
		if typ == "eXIf" {
			return append([]byte(nil), raw[i+8:i+8+n]...), nil
		}
		if typ == "IEND" {
			return nil, nil
		}
		i += 12 + n
	}
	return nil, nil
}

func splicePNGMeta(original, encoded []byte) ([]byte, error) {
	tiff, err := pngEXIF(original)
	if err != nil {
		return nil, err
	}
	if tiff == nil {
		return nil, fmt.Errorf("EXIF orientation tag is missing")
	}
	if err := setIFD0Orientation(tiff); err != nil {
		return nil, err
	}
	return insertPNGEXIF(encoded, tiff)
}

func insertPNGEXIF(pngBytes, tiff []byte) ([]byte, error) {
	chunk := exifChunk(tiff)
	if !pngMagic(pngBytes) {
		return nil, fmt.Errorf("not a PNG")
	}
	i := 8
	for i+12 <= len(pngBytes) {
		n := int(binary.BigEndian.Uint32(pngBytes[i : i+4]))
		if i+12+n > len(pngBytes) {
			return nil, fmt.Errorf("truncated PNG")
		}
		if string(pngBytes[i+4:i+8]) == "IEND" {
			out := make([]byte, 0, len(pngBytes)+len(chunk))
			out = append(out, pngBytes[:i]...)
			out = append(out, chunk...)
			return append(out, pngBytes[i:]...), nil
		}
		i += 12 + n
	}
	return nil, fmt.Errorf("truncated PNG")
}

func exifChunk(data []byte) []byte {
	buf := make([]byte, 12+len(data))
	binary.BigEndian.PutUint32(buf[0:4], uint32(len(data)))
	copy(buf[4:8], "eXIf")
	copy(buf[8:], data)
	sum := crc32.ChecksumIEEE(buf[4 : 8+len(data)])
	binary.BigEndian.PutUint32(buf[8+len(data):], sum)
	return buf
}

func tiffOrientation(tiff []byte) (int, error) {
	off, le, err := ifd0Orientation(tiff)
	if err != nil || off < 0 {
		return 0, err
	}
	v := int(u16at(tiff[off:], le))
	if v < 1 || v > 8 {
		return 0, fmt.Errorf("unsupported EXIF orientation %d", v)
	}
	return v, nil
}

func setIFD0Orientation(tiff []byte) error {
	off, le, err := ifd0Orientation(tiff)
	if err != nil {
		return err
	}
	if off < 0 {
		return fmt.Errorf("EXIF orientation tag is missing")
	}
	if le {
		tiff[off] = 1
		tiff[off+1] = 0
		return nil
	}
	tiff[off] = 0
	tiff[off+1] = 1
	return nil
}

func ifd0Orientation(tiff []byte) (int, bool, error) {
	if len(tiff) < 8 {
		return 0, false, fmt.Errorf("truncated EXIF")
	}
	le := false
	switch string(tiff[0:2]) {
	case "II":
		le = true
	case "MM":
		le = false
	default:
		return 0, false, fmt.Errorf("truncated EXIF")
	}
	if u16at(tiff[2:], le) != 42 {
		return 0, le, fmt.Errorf("truncated EXIF")
	}
	ifd := int(u32at(tiff[4:], le))
	if ifd < 8 || ifd+2 > len(tiff) {
		return 0, le, fmt.Errorf("truncated EXIF")
	}
	n := int(u16at(tiff[ifd:], le))
	p := ifd + 2
	for i := 0; i < n; i++ {
		if p+12 > len(tiff) {
			return 0, le, fmt.Errorf("truncated EXIF")
		}
		tag := u16at(tiff[p:], le)
		typ := u16at(tiff[p+2:], le)
		cnt := u32at(tiff[p+4:], le)
		if tag == 0x0112 {
			if typ != 3 || cnt != 1 {
				return 0, le, fmt.Errorf("unsupported EXIF orientation encoding")
			}
			return p + 8, le, nil
		}
		p += 12
	}
	return -1, le, nil
}

func u16at(b []byte, le bool) uint16 {
	if le {
		return uint16(b[0]) | uint16(b[1])<<8
	}
	return uint16(b[0])<<8 | uint16(b[1])
}

func u32at(b []byte, le bool) uint32 {
	if le {
		return uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16 | uint32(b[3])<<24
	}
	return uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3])
}
