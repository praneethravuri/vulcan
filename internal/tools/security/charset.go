package security

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"strconv"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
)

func charset(name string) (string, error) {
	switch strings.ToLower(name) {
	case "alnum":
		return "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789", nil
	case "alpha":
		return "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ", nil
	case "hex":
		return "0123456789abcdef", nil
	case "ascii":
		return "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*()-_=+[]{}<>?", nil
	default:
		return "", fmt.Errorf("unknown charset %q (alnum|alpha|hex|ascii)", name)
	}
}

func randomFrom(set string, n int) (string, error) {
	if n < 1 {
		return "", fmt.Errorf("length must be >= 1")
	}
	var b strings.Builder
	max := big.NewInt(int64(len(set)))
	for i := 0; i < n; i++ {
		idx, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		b.WriteByte(set[idx.Int64()])
	}
	return b.String(), nil
}

func positiveInt(in registry.Input, key, def string) (int, error) {
	v := def
	if in.Flags != nil {
		if set, ok := in.Flags[key]; ok {
			v = set
		}
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("invalid --%s %q", key, v)
	}
	if n < 1 {
		return 0, fmt.Errorf("--%s must be >= 1", key)
	}
	return n, nil
}
