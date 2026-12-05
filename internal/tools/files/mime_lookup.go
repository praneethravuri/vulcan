package files

import (
	"context"
	"fmt"
	"mime"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

var mimeToExt = map[string][]string{
	"image/png":         {".png"},
	"image/jpeg":        {".jpg", ".jpeg"},
	"image/gif":         {".gif"},
	"image/webp":        {".webp"},
	"application/pdf":   {".pdf"},
	"application/zip":   {".zip"},
	"application/json":  {".json"},
	"application/gzip":  {".gz"},
	"text/plain":        {".txt"},
	"text/html":         {".html", ".htm"},
	"text/css":          {".css"},
	"text/javascript":   {".js"},
	"application/xml":   {".xml"},
	"text/csv":          {".csv"},
}

func mimeLookup(ctx context.Context, in registry.Input) (registry.Output, error) {
	q := strings.TrimSpace(toolutil.Flag(in, "in", ""))
	if q == "" {
		if len(in.Args) == 0 {
			return registry.Output{}, fmt.Errorf("mime-lookup requires an extension or MIME type argument")
		}
		q = strings.TrimSpace(in.Args[0])
	}
	if q == "" {
		return registry.Output{}, fmt.Errorf("mime-lookup requires an extension or MIME type argument")
	}
	if strings.Contains(q, "/") {
		exts, ok := mimeToExt[strings.ToLower(q)]
		if !ok {
			return registry.Output{}, fmt.Errorf("unknown MIME type %q", q)
		}
		return registry.Output{
			Stdout:      strings.Join(exts, "\n") + "\n",
			ContentType: "text/plain",
			Meta: map[string]any{
				"mime":       q,
				"extensions": exts,
			},
		}, nil
	}
	ext := q
	if !strings.HasPrefix(ext, ".") {
		ext = "." + ext
	}
	mt := mime.TypeByExtension(ext)
	if mt == "" {
		if mapped := extToMime(ext); mapped != "" {
			mt = mapped
		}
	}
	if mt == "" {
		return registry.Output{}, fmt.Errorf("unknown extension %q", ext)
	}
	if i := strings.IndexByte(mt, ';'); i >= 0 {
		mt = strings.TrimSpace(mt[:i])
	}
	return registry.Output{
		Stdout:      mt + "\n",
		ContentType: "text/plain",
		Meta: map[string]any{
			"extension": ext,
			"mime":      mt,
		},
	}, nil
}

func extToMime(ext string) string {
	for mt, exts := range mimeToExt {
		for _, e := range exts {
			if strings.EqualFold(e, ext) {
				return mt
			}
		}
	}
	return ""
}
