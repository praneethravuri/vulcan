package security

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strconv"

	"github.com/praneethravuri/vulcan/internal/registry"
)

func randomBase64(ctx context.Context, in registry.Input) (registry.Output, error) {
	return randomEncoded(in, 32, base64.StdEncoding.EncodeToString)
}

func randomHex(ctx context.Context, in registry.Input) (registry.Output, error) {
	return randomEncoded(in, 16, hex.EncodeToString)
}

func randomEncoded(in registry.Input, defBytes int, encode func([]byte) string) (registry.Output, error) {
	n := defBytes
	if v := in.Flag("length", ""); v != "" {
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
	return registry.Output{Stdout: encode(b) + "\n", ContentType: "text/plain"}, nil
}
