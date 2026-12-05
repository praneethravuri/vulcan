package security

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"strings"

	"github.com/praneethravuri/agent-tools/internal/registry"
	"github.com/praneethravuri/agent-tools/internal/toolutil"
)

// Register wave-1 security tools.
func Register(reg *registry.Registry) {
	reg.MustRegister("password-generator", passwordGenerator)
	reg.MustRegister("pin-generator", pinGenerator)
	reg.MustRegister("passphrase-generator", passphraseGenerator)
	reg.MustRegister("random-string", randomString)
	reg.MustRegister("jwt-decoder", jwtDecoder)
}

func passwordGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	length := 16
	if v := toolutil.Flag(in, "length", "16"); v != "" {
		var n int
		if _, err := fmt.Sscanf(v, "%d", &n); err == nil && n > 0 {
			length = n
		}
	}
	charsetName := toolutil.Flag(in, "charset", "alnum")
	set, err := charset(charsetName)
	if err != nil {
		return registry.Output{}, err
	}
	out, err := randomFrom(set, length)
	if err != nil {
		return registry.Output{}, err
	}
	return registry.Output{Stdout: out + "\n", ContentType: "text/plain", Meta: map[string]any{"length": length, "charset": charsetName}}, nil
}

func pinGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	length := 6
	if v := toolutil.Flag(in, "length", "6"); v != "" {
		var n int
		if _, err := fmt.Sscanf(v, "%d", &n); err == nil && n > 0 {
			length = n
		}
	}
	out, err := randomFrom("0123456789", length)
	if err != nil {
		return registry.Output{}, err
	}
	return registry.Output{Stdout: out + "\n", ContentType: "text/plain", Meta: map[string]any{"length": length}}, nil
}

var passphraseWords = []string{
	"alpha", "bravo", "cedar", "delta", "ember", "falcon", "grove", "harbor",
	"ivory", "jade", "kite", "lunar", "maple", "nova", "orbit", "pine",
	"quartz", "river", "sage", "tide", "umbra", "vale", "willow", "xenon",
	"yellow", "zephyr", "anchor", "beacon", "cinder", "drift",
}

func passphraseGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	count := 4
	if v := toolutil.Flag(in, "count", "4"); v != "" {
		var n int
		if _, err := fmt.Sscanf(v, "%d", &n); err == nil && n > 0 {
			count = n
		}
	}
	words := make([]string, count)
	for i := 0; i < count; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(passphraseWords))))
		if err != nil {
			return registry.Output{}, err
		}
		words[i] = passphraseWords[n.Int64()]
	}
	out := strings.Join(words, "-")
	return registry.Output{Stdout: out + "\n", ContentType: "text/plain", Meta: map[string]any{"words": count}}, nil
}

func randomString(ctx context.Context, in registry.Input) (registry.Output, error) {
	return passwordGenerator(ctx, in)
}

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

func jwtDecoder(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	s = strings.TrimSpace(s)
	parts := strings.Split(s, ".")
	if len(parts) < 2 {
		return registry.Output{}, fmt.Errorf("jwt must have at least header.payload")
	}
	header, err := decodeJWTPart(parts[0])
	if err != nil {
		return registry.Output{}, fmt.Errorf("header: %w", err)
	}
	payload, err := decodeJWTPart(parts[1])
	if err != nil {
		return registry.Output{}, fmt.Errorf("payload: %w", err)
	}
	result := map[string]any{
		"header":  header,
		"payload": payload,
	}
	if len(parts) > 2 {
		result["signature"] = parts[2]
	}
	b, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return registry.Output{}, err
	}
	return registry.Output{Stdout: string(b) + "\n", ContentType: "application/json"}, nil
}

func decodeJWTPart(part string) (any, error) {
	raw, err := base64.RawURLEncoding.DecodeString(part)
	if err != nil {
		raw, err = base64.URLEncoding.DecodeString(part)
		if err != nil {
			return nil, err
		}
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, err
	}
	return v, nil
}
