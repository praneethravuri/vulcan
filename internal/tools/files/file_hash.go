package files

import (
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"hash"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func fileHash(ctx context.Context, in registry.Input) (registry.Output, error) {
	raw, err := toolutil.ReadBytes(in)
	if err != nil {
		return registry.Output{}, err
	}
	algo := strings.ToLower(toolutil.Flag(in, "algo", "sha256"))
	var h hash.Hash
	switch algo {
	case "sha1":
		h = sha1.New()
	case "sha256":
		h = sha256.New()
	case "sha384":
		h = sha512.New384()
	case "sha512":
		h = sha512.New()
	default:
		return registry.Output{}, fmt.Errorf("unsupported algo %q (sha1|sha256|sha384|sha512)", algo)
	}
	_, _ = h.Write(raw)
	sum := hex.EncodeToString(h.Sum(nil))
	return registry.Output{
		Stdout:      sum + "\n",
		ContentType: "text/plain",
		Meta: map[string]any{
			"algo":  algo,
			"hex":   sum,
			"bytes": len(raw),
		},
	}, nil
}
