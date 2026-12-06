package files

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func encryptFile(ctx context.Context, in registry.Input) (registry.Output, error) {
	b, err := toolutil.ReadBytes(in)
	if err != nil {
		return registry.Output{}, err
	}
	pass, err := requirePassphrase(in)
	if err != nil {
		return registry.Output{}, err
	}
	salt, err := toolutil.NewPassphraseSalt()
	if err != nil {
		return registry.Output{}, err
	}
	gcm, err := gcmFromPassphrase(pass, salt)
	if err != nil {
		return registry.Output{}, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return registry.Output{}, err
	}
	sealed := gcm.Seal(nonce, nonce, b, nil)
	return toolutil.EmitBytes(in, append(salt, sealed...), "application/octet-stream", map[string]any{"encrypted": true})
}

func decryptFile(ctx context.Context, in registry.Input) (registry.Output, error) {
	b, err := toolutil.ReadBytes(in)
	if err != nil {
		return registry.Output{}, err
	}
	pass, err := requirePassphrase(in)
	if err != nil {
		return registry.Output{}, err
	}
	salt, rest, err := toolutil.SplitPassphraseSalt(b)
	if err != nil {
		return registry.Output{}, err
	}
	gcm, err := gcmFromPassphrase(pass, salt)
	if err != nil {
		return registry.Output{}, err
	}
	if len(rest) < gcm.NonceSize() {
		return registry.Output{}, fmt.Errorf("ciphertext too short")
	}
	nonce, ct := rest[:gcm.NonceSize()], rest[gcm.NonceSize():]
	plain, err := gcm.Open(nil, nonce, ct, nil)
	if err != nil {
		return registry.Output{}, err
	}
	return toolutil.EmitBytes(in, plain, "application/octet-stream", map[string]any{"decrypted": true})
}

func requirePassphrase(in registry.Input) (string, error) {
	pass := toolutil.Flag(in, "passphrase", "")
	if pass == "" {
		return "", fmt.Errorf("--passphrase is required")
	}
	return pass, nil
}

func gcmFromPassphrase(pass string, salt []byte) (cipher.AEAD, error) {
	key := toolutil.DeriveKeyPBKDF2(pass, salt)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func requireInputPath(in registry.Input) (string, error) {
	path := toolutil.Flag(in, "in", "")
	if path == "" && len(in.Args) > 0 {
		path = in.Args[0]
	}
	if path == "" {
		return "", fmt.Errorf("--in or path arg required")
	}
	return path, nil
}

func fileInspector(ctx context.Context, in registry.Input) (registry.Output, error) {
	path, err := requireInputPath(in)
	if err != nil {
		return registry.Output{}, err
	}
	st, err := os.Stat(path)
	if err != nil {
		return registry.Output{}, err
	}
	meta := map[string]any{
		"path":    path,
		"name":    st.Name(),
		"size":    st.Size(),
		"mode":    st.Mode().String(),
		"modtime": st.ModTime().UTC().Format("2006-01-02T15:04:05Z"),
		"isdir":   st.IsDir(),
	}
	raw, _ := json.MarshalIndent(meta, "", "  ")
	return registry.Output{Stdout: string(raw) + "\n", ContentType: "application/json", Meta: meta}, nil
}

func folderInspector(ctx context.Context, in registry.Input) (registry.Output, error) {
	path, err := requireInputPath(in)
	if err != nil {
		return registry.Output{}, err
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return registry.Output{}, err
	}
	var lines []string
	var files, dirs int
	var total int64
	for _, e := range entries {
		info, err := e.Info()
		if err != nil {
			continue
		}
		kind := "file"
		if e.IsDir() {
			kind = "dir"
			dirs++
		} else {
			files++
			total += info.Size()
		}
		lines = append(lines, fmt.Sprintf("%s\t%d\t%s", kind, info.Size(), e.Name()))
	}
	sort.Strings(lines)
	meta := map[string]any{"path": path, "files": files, "dirs": dirs, "bytes": total}
	return registry.Output{Stdout: strings.Join(lines, "\n") + "\n", ContentType: "text/plain", Meta: meta}, nil
}

func duplicateFiles(ctx context.Context, in registry.Input) (registry.Output, error) {
	roots := in.Args
	if len(roots) == 0 {
		if p := toolutil.Flag(in, "in", ""); p != "" {
			roots = []string{p}
		}
	}
	if len(roots) == 0 {
		return registry.Output{}, fmt.Errorf("need paths")
	}
	byHash := map[string][]string{}
	for _, root := range roots {
		_ = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() {
				return nil
			}
			b, err := os.ReadFile(path)
			if err != nil {
				return nil
			}
			sum := fmt.Sprintf("%x", sha256.Sum256(b))
			byHash[sum] = append(byHash[sum], path)
			return nil
		})
	}
	var lines []string
	for sum, paths := range byHash {
		if len(paths) < 2 {
			continue
		}
		sort.Strings(paths)
		lines = append(lines, sum+"\t"+strings.Join(paths, "\t"))
	}
	sort.Strings(lines)
	out := strings.Join(lines, "\n")
	if out != "" {
		out += "\n"
	}
	return registry.Output{Stdout: out, ContentType: "text/plain", Meta: map[string]any{"groups": len(lines)}}, nil
}

func batchRename(ctx context.Context, in registry.Input) (registry.Output, error) {
	find := toolutil.Flag(in, "find", "")
	repl := toolutil.Flag(in, "replace", "")
	if find == "" {
		return registry.Output{}, fmt.Errorf("--find is required")
	}
	apply := toolutil.Flag(in, "apply", "false") == "true"
	var lines []string
	for _, path := range in.Args {
		base := filepath.Base(path)
		next := strings.ReplaceAll(base, find, repl)
		if next == base {
			continue
		}
		dest := filepath.Join(filepath.Dir(path), next)
		lines = append(lines, path+" -> "+dest)
		if apply {
			if err := os.Rename(path, dest); err != nil {
				return registry.Output{}, err
			}
		}
	}
	out := strings.Join(lines, "\n")
	if out != "" {
		out += "\n"
	}
	return registry.Output{Stdout: out, ContentType: "text/plain", Meta: map[string]any{"apply": apply, "count": len(lines)}}, nil
}
