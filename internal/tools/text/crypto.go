package text

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func encryptText(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	pass := toolutil.Flag(in, "passphrase", "")
	if pass == "" {
		return registry.Output{}, fmt.Errorf("--passphrase is required")
	}
	salt, err := toolutil.NewPassphraseSalt()
	if err != nil {
		return registry.Output{}, err
	}
	key := toolutil.DeriveKeyPBKDF2(pass, salt)
	block, err := aes.NewCipher(key)
	if err != nil {
		return registry.Output{}, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return registry.Output{}, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return registry.Output{}, err
	}
	sealed := gcm.Seal(nonce, nonce, []byte(s), nil)
	out := base64.StdEncoding.EncodeToString(append(salt, sealed...))
	return registry.Output{Stdout: out + "\n", ContentType: "text/plain", Meta: map[string]any{"encoding": "pbkdf2-aes-gcm+base64"}}, nil
}

func decryptText(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	pass := toolutil.Flag(in, "passphrase", "")
	if pass == "" {
		return registry.Output{}, fmt.Errorf("--passphrase is required")
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(s))
	if err != nil {
		return registry.Output{}, fmt.Errorf("decode ciphertext: %w", err)
	}
	salt, rest, err := toolutil.SplitPassphraseSalt(raw)
	if err != nil {
		return registry.Output{}, err
	}
	key := toolutil.DeriveKeyPBKDF2(pass, salt)
	block, err := aes.NewCipher(key)
	if err != nil {
		return registry.Output{}, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return registry.Output{}, err
	}
	if len(rest) < gcm.NonceSize() {
		return registry.Output{}, fmt.Errorf("ciphertext too short")
	}
	nonce, ct := rest[:gcm.NonceSize()], rest[gcm.NonceSize():]
	plain, err := gcm.Open(nil, nonce, ct, nil)
	if err != nil {
		return registry.Output{}, fmt.Errorf("decrypt: %w", err)
	}
	return registry.Output{Stdout: string(plain), ContentType: "text/plain"}, nil
}
