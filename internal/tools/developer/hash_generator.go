package developer

import (
	"context"
	"crypto/hmac"
	"crypto/md5"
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

func hashGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	algo := strings.ToLower(toolutil.Flag(in, "algo", "sha256"))
	var h hash.Hash
	switch algo {
	case "md5":
		h = md5.New()
	case "sha1":
		h = sha1.New()
	case "sha256":
		h = sha256.New()
	case "sha384":
		h = sha512.New384()
	case "sha512":
		h = sha512.New()
	case "hmac-sha256":
		key := toolutil.Flag(in, "key", "")
		if key == "" {
			return registry.Output{}, fmt.Errorf("--key required for hmac-sha256")
		}
		h = hmac.New(sha256.New, []byte(key))
	default:
		return registry.Output{}, fmt.Errorf("unsupported algo %q (md5|sha1|sha256|sha384|sha512|hmac-sha256)", algo)
	}
	_, _ = h.Write([]byte(s))
	sum := hex.EncodeToString(h.Sum(nil))
	return registry.Output{
		Stdout:      sum + "\n",
		ContentType: "text/plain",
		Meta:        map[string]any{"algo": algo, "hex": sum},
	}, nil
}
