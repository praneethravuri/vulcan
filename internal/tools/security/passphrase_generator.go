package security

import (
	"context"
	"crypto/rand"
	"math/big"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
)

var passphraseWords = []string{
	"alpha", "bravo", "cedar", "delta", "ember", "falcon", "grove", "harbor",
	"ivory", "jade", "kite", "lunar", "maple", "nova", "orbit", "pine",
	"quartz", "river", "sage", "tide", "umbra", "vale", "willow", "xenon",
	"yellow", "zephyr", "anchor", "beacon", "cinder", "drift",
}

func passphraseGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	key := "count"
	def := "4"
	if in.Flags != nil {
		if _, ok := in.Flags["words"]; ok {
			if _, hasCount := in.Flags["count"]; !hasCount {
				key = "words"
			}
		}
	}
	count, err := positiveInt(in, key, def)
	if err != nil {
		return registry.Output{}, err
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
