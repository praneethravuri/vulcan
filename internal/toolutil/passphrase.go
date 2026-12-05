package toolutil

import (
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"io"

	"golang.org/x/crypto/pbkdf2"
)

const (
	PassphraseSaltSize = 16
	PassphraseKeySize  = 32
	PassphraseIters    = 210000
)

func NewPassphraseSalt() ([]byte, error) {
	salt := make([]byte, PassphraseSaltSize)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return nil, err
	}
	return salt, nil
}

func DeriveKeyPBKDF2(passphrase string, salt []byte) []byte {
	return pbkdf2.Key([]byte(passphrase), salt, PassphraseIters, PassphraseKeySize, sha256.New)
}

func SplitPassphraseSalt(payload []byte) (salt, rest []byte, err error) {
	if len(payload) < PassphraseSaltSize {
		return nil, nil, fmt.Errorf("ciphertext too short")
	}
	return payload[:PassphraseSaltSize], payload[PassphraseSaltSize:], nil
}
