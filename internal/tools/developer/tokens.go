package developer

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/x509"
	"encoding/base32"
	"encoding/pem"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func rsaKeyGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	bits, _ := strconv.Atoi(toolutil.Flag(in, "bits", "2048"))
	key, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		return registry.Output{}, err
	}
	priv := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
	pubBytes, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		return registry.Output{}, err
	}
	pub := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubBytes})
	out := string(priv) + string(pub)
	return registry.Output{Stdout: out, ContentType: "text/plain", Meta: map[string]any{"bits": bits}}, nil
}

func nanoidGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	n, _ := strconv.Atoi(toolutil.Flag(in, "length", "21"))
	const alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ_abcdefghijklmnopqrstuvwxyz-"
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return registry.Output{}, err
	}
	out := make([]byte, n)
	for i := range out {
		out[i] = alphabet[int(b[i])%len(alphabet)]
	}
	return registry.Output{Stdout: string(out) + "\n", ContentType: "text/plain"}, nil
}

func totpGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	secret := toolutil.Flag(in, "secret", "JBSWY3DPEHPK3PXP")
	period, _ := strconv.ParseInt(toolutil.Flag(in, "period", "30"), 10, 64)
	digits, _ := strconv.Atoi(toolutil.Flag(in, "digits", "6"))
	counter := time.Now().Unix() / period
	code, err := hotp(secret, counter, digits)
	if err != nil {
		return registry.Output{}, err
	}
	return registry.Output{Stdout: code + "\n", ContentType: "text/plain", Meta: map[string]any{"period": period}}, nil
}

func hotp(secret string, counter int64, digits int) (string, error) {
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(strings.ToUpper(strings.ReplaceAll(secret, " ", "")))
	if err != nil {
		key, err = base32.StdEncoding.DecodeString(strings.ToUpper(secret))
		if err != nil {
			return "", err
		}
	}
	msg := make([]byte, 8)
	for i := 7; i >= 0; i-- {
		msg[i] = byte(counter)
		counter >>= 8
	}
	mac := hmac.New(sha1.New, key)
	mac.Write(msg)
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0x0f
	bin := (int(sum[offset])&0x7f)<<24 | (int(sum[offset+1])&0xff)<<16 | (int(sum[offset+2])&0xff)<<8 | (int(sum[offset+3]) & 0xff)
	mod := 1
	for i := 0; i < digits; i++ {
		mod *= 10
	}
	return fmt.Sprintf("%0*d", digits, bin%mod), nil
}
