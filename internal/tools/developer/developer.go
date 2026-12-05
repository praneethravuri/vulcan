package developer

import (
	"context"
	"crypto/hmac"
	"crypto/md5"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"hash"
	"net/url"
	"strings"

	"github.com/praneethravuri/agent-tools/internal/registry"
	"github.com/praneethravuri/agent-tools/internal/toolutil"
)

// Register wave-1 developer tools.
func Register(reg *registry.Registry) {
	reg.MustRegister("base64", base64Encode)
	reg.MustRegister("base64-decode", base64Decode)
	reg.MustRegister("hash-generator", hashGenerator)
	reg.MustRegister("uuid-generator", uuidGenerator)
	reg.MustRegister("url-encoder", urlEncoder)
	reg.MustRegister("url-decoder", urlDecoder)
}

func base64Encode(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	out := base64.StdEncoding.EncodeToString([]byte(s))
	return registry.Output{Stdout: out + "\n", ContentType: "text/plain"}, nil
}

func base64Decode(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	s = strings.TrimSpace(s)
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		b, err = base64.RawStdEncoding.DecodeString(s)
		if err != nil {
			return registry.Output{}, fmt.Errorf("base64 decode: %w", err)
		}
	}
	return registry.Output{Stdout: string(b), ContentType: "text/plain"}, nil
}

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

func uuidGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	count := 1
	if v := toolutil.Flag(in, "count", "1"); v != "" {
		var n int
		if _, err := fmt.Sscanf(v, "%d", &n); err == nil && n > 0 {
			count = n
		}
	}
	var lines []string
	for i := 0; i < count; i++ {
		id, err := newUUIDv4()
		if err != nil {
			return registry.Output{}, err
		}
		lines = append(lines, id)
	}
	return registry.Output{Stdout: strings.Join(lines, "\n") + "\n", ContentType: "text/plain"}, nil
}

func newUUIDv4() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:]), nil
}

func urlEncoder(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	return registry.Output{Stdout: url.QueryEscape(s) + "\n", ContentType: "text/plain"}, nil
}

func urlDecoder(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	out, err := url.QueryUnescape(strings.TrimSpace(s))
	if err != nil {
		return registry.Output{}, fmt.Errorf("url decode: %w", err)
	}
	return registry.Output{Stdout: out + "\n", ContentType: "text/plain"}, nil
}
