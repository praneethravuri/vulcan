package files

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

type archiveKind string

const (
	archiveZip  archiveKind = "zip"
	archiveTar  archiveKind = "tar"
	archiveGzip archiveKind = "gzip"
)

var archiveInspectors = map[archiveKind]func([]byte) (map[string]any, error){
	archiveZip:  inspectZip,
	archiveTar:  inspectTar,
	archiveGzip: inspectGzip,
}

func archiveInspect(ctx context.Context, in registry.Input) (registry.Output, error) {
	raw, _, err := readInputBytes(in)
	if err != nil {
		return registry.Output{}, err
	}
	kind, err := resolveArchiveKind(raw, toolutil.Flag(in, "format", ""))
	if err != nil {
		return registry.Output{}, err
	}
	inspect := archiveInspectors[kind]
	meta, err := inspect(raw)
	if err != nil {
		return registry.Output{}, err
	}
	meta["format"] = string(kind)
	body, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return registry.Output{}, err
	}
	return registry.Output{
		Stdout:      string(body) + "\n",
		ContentType: "application/json",
		Meta:        meta,
	}, nil
}

func resolveArchiveKind(raw []byte, declared string) (archiveKind, error) {
	detected := sniffArchive(raw)
	want := archiveKind(strings.ToLower(strings.TrimSpace(declared)))
	if want == "" {
		if detected == "" {
			return "", fmt.Errorf("unrecognized archive")
		}
		return detected, nil
	}
	switch want {
	case archiveZip, archiveTar, archiveGzip:
	default:
		return "", fmt.Errorf("unsupported format %q (zip|tar|gzip)", declared)
	}
	if detected != want {
		got := string(detected)
		if got == "" {
			got = "unrecognized"
		}
		return "", fmt.Errorf("format %q does not match input %q", want, got)
	}
	return want, nil
}

func sniffArchive(raw []byte) archiveKind {
	if len(raw) >= 2 && raw[0] == 0x1f && raw[1] == 0x8b {
		return archiveGzip
	}
	if isZipMagic(raw) {
		return archiveZip
	}
	if isTar(raw) {
		return archiveTar
	}
	return ""
}

func isZipMagic(raw []byte) bool {
	if len(raw) < 4 || raw[0] != 'P' || raw[1] != 'K' {
		return false
	}
	switch {
	case raw[2] == 0x03 && raw[3] == 0x04:
		return true
	case raw[2] == 0x05 && raw[3] == 0x06:
		return true
	case raw[2] == 0x07 && raw[3] == 0x08:
		return true
	default:
		return false
	}
}

func isTar(raw []byte) bool {
	if len(raw) < 512 {
		return false
	}
	if bytes.Count(raw[:512], []byte{0}) == 512 {
		return true
	}
	return tarHeaderChecksum(raw[:512])
}

func tarHeaderChecksum(header []byte) bool {
	var sum int
	for i, c := range header {
		if i >= 148 && i < 156 {
			sum += ' '
		} else {
			sum += int(c)
		}
	}
	field := strings.Trim(string(header[148:156]), " \x00")
	if field == "" {
		return false
	}
	parsed, err := strconv.ParseInt(field, 8, 64)
	if err != nil {
		return false
	}
	return int(parsed) == sum
}

func inspectZip(raw []byte) (map[string]any, error) {
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return nil, fmt.Errorf("open zip: %w", err)
	}
	entries := make([]map[string]any, 0, len(zr.File))
	for _, f := range zr.File {
		entries = append(entries, map[string]any{
			"name":              f.Name,
			"compressed_size":   f.CompressedSize64,
			"uncompressed_size": f.UncompressedSize64,
			"method":            f.Method,
		})
	}
	return map[string]any{
		"count":   len(entries),
		"entries": entries,
	}, nil
}

func inspectTar(raw []byte) (map[string]any, error) {
	tr := tar.NewReader(bytes.NewReader(raw))
	entries := make([]map[string]any, 0)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("open tar: %w", err)
		}
		entry := map[string]any{
			"name":    hdr.Name,
			"size":    hdr.Size,
			"mode":    hdr.Mode,
			"type":    tarKind(hdr.Typeflag),
			"modtime": hdr.ModTime.UTC().Format(time.RFC3339),
		}
		if hdr.Linkname != "" {
			entry["linkname"] = hdr.Linkname
		}
		entries = append(entries, entry)
	}
	return map[string]any{
		"count":   len(entries),
		"entries": entries,
	}, nil
}

func tarKind(flag byte) string {
	switch flag {
	case tar.TypeReg, tar.TypeRegA:
		return "file"
	case tar.TypeDir:
		return "dir"
	case tar.TypeSymlink:
		return "symlink"
	case tar.TypeLink:
		return "link"
	default:
		return "other"
	}
}

func inspectGzip(raw []byte) (map[string]any, error) {
	zr, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("open gzip: %w", err)
	}
	_ = zr.Close()
	meta := map[string]any{
		"compressed_bytes": len(raw),
		"method":           int(raw[2]),
		"name":             zr.Header.Name,
		"comment":          zr.Header.Comment,
		"os":               int(zr.Header.OS),
	}
	if zr.Header.ModTime.IsZero() {
		meta["mtime"] = int64(0)
	} else {
		meta["mtime"] = zr.Header.ModTime.Unix()
	}
	if len(raw) >= 18 {
		crc := binary.LittleEndian.Uint32(raw[len(raw)-8 : len(raw)-4])
		isize := binary.LittleEndian.Uint32(raw[len(raw)-4:])
		meta["crc32"] = fmt.Sprintf("%08x", crc)
		meta["isize"] = isize
	}
	return meta, nil
}
