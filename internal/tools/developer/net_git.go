package developer

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/x509"
	"encoding/base32"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"math"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func cidrSplitter(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	_, network, err := net.ParseCIDR(strings.TrimSpace(s))
	if err != nil {
		return registry.Output{}, err
	}
	ones, bits := network.Mask.Size()
	newPrefix, err := strconv.Atoi(toolutil.Flag(in, "prefix", strconv.Itoa(ones+1)))
	if err != nil || newPrefix <= ones || newPrefix > bits {
		return registry.Output{}, fmt.Errorf("invalid --prefix")
	}
	step := 1 << (bits - newPrefix)
	ip := network.IP.To4()
	if ip == nil {
		return registry.Output{}, fmt.Errorf("IPv4 only")
	}
	base := uint32(ip[0])<<24 | uint32(ip[1])<<16 | uint32(ip[2])<<8 | uint32(ip[3])
	count := 1 << (newPrefix - ones)
	var lines []string
	for i := 0; i < count; i++ {
		v := base + uint32(i*step)
		lines = append(lines, fmt.Sprintf("%d.%d.%d.%d/%d", v>>24, (v>>16)&0xff, (v>>8)&0xff, v&0xff, newPrefix))
	}
	return registry.Output{Stdout: strings.Join(lines, "\n") + "\n", ContentType: "text/plain"}, nil
}

func ipConverter(ctx context.Context, in registry.Input) (registry.Output, error) {
	s := strings.TrimSpace(mustText(in))
	if ip := net.ParseIP(s); ip != nil {
		ip4 := ip.To4()
		if ip4 == nil {
			return registry.Output{}, fmt.Errorf("IPv4 only")
		}
		n := uint32(ip4[0])<<24 | uint32(ip4[1])<<16 | uint32(ip4[2])<<8 | uint32(ip4[3])
		return registry.Output{Stdout: fmt.Sprintf("%d\n", n), ContentType: "text/plain", Meta: map[string]any{"int": n}}, nil
	}
	n, err := strconv.ParseUint(s, 10, 32)
	if err != nil {
		return registry.Output{}, err
	}
	out := fmt.Sprintf("%d.%d.%d.%d\n", byte(n>>24), byte(n>>16), byte(n>>8), byte(n))
	return registry.Output{Stdout: out, ContentType: "text/plain"}, nil
}

func ipRangeToCIDR(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	parts := strings.Fields(s)
	if len(parts) < 2 {
		parts = strings.Split(strings.TrimSpace(s), "-")
	}
	if len(parts) < 2 {
		return registry.Output{}, fmt.Errorf("need start and end IPs")
	}
	start := net.ParseIP(strings.TrimSpace(parts[0])).To4()
	end := net.ParseIP(strings.TrimSpace(parts[1])).To4()
	if start == nil || end == nil {
		return registry.Output{}, fmt.Errorf("invalid IPv4 range")
	}
	sInt := uint32(start[0])<<24 | uint32(start[1])<<16 | uint32(start[2])<<8 | uint32(start[3])
	eInt := uint32(end[0])<<24 | uint32(end[1])<<16 | uint32(end[2])<<8 | uint32(end[3])
	if eInt < sInt {
		return registry.Output{}, fmt.Errorf("end before start")
	}
	mask := 32
	for mask > 0 {
		bit := uint32(1) << uint(32-mask)
		if sInt&bit != 0 || sInt+bit-1 > eInt {
			break
		}
		mask--
	}
	out := fmt.Sprintf("%d.%d.%d.%d/%d\n", start[0], start[1], start[2], start[3], mask)
	return registry.Output{Stdout: out, ContentType: "text/plain"}, nil
}

func ipv6Calculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	ip := net.ParseIP(strings.TrimSpace(s))
	if ip == nil || ip.To4() != nil {
		return registry.Output{}, fmt.Errorf("need IPv6 address")
	}
	return registry.Output{
		Stdout:      fmt.Sprintf("canonical: %s\nexpanded: %s\n", ip.String(), expandIPv6(ip)),
		ContentType: "text/plain",
	}, nil
}

func expandIPv6(ip net.IP) string {
	ip = ip.To16()
	parts := make([]string, 8)
	for i := 0; i < 8; i++ {
		parts[i] = fmt.Sprintf("%04x", uint16(ip[i*2])<<8|uint16(ip[i*2+1]))
	}
	return strings.Join(parts, ":")
}

func gitBranchName(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	s = strings.ToLower(s)
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else if r == ' ' || r == '_' || r == '/' {
			b.WriteByte('-')
		}
	}
	out := strings.Trim(b.String(), "-")
	prefix := toolutil.Flag(in, "prefix", "")
	if prefix != "" {
		out = prefix + "/" + out
	}
	return registry.Output{Stdout: out + "\n", ContentType: "text/plain"}, nil
}

func gitCommands(ctx context.Context, in registry.Input) (registry.Output, error) {
	out := `git status
git add -p
git commit -m "message"
git pull --rebase
git push
git checkout -b topic/name
git log --oneline -20
`
	return registry.Output{Stdout: out, ContentType: "text/plain"}, nil
}

func githubURLParser(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	s = strings.TrimSpace(s)
	s = strings.TrimSuffix(s, ".git")
	parts := strings.Split(s, "/")
	meta := map[string]any{"url": s}
	if len(parts) >= 2 {
		meta["owner"] = parts[len(parts)-2]
		meta["repo"] = parts[len(parts)-1]
	}
	b, _ := json.MarshalIndent(meta, "", "  ")
	return registry.Output{Stdout: string(b) + "\n", ContentType: "application/json", Meta: meta}, nil
}

func gitignoreGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	kind := strings.ToLower(toolutil.Flag(in, "stack", "go"))
	templates := map[string]string{
		"go":     "bin/\ndist/\n*.exe\n*.test\ncoverage.out\n.idea/\n.vscode/\n",
		"node":   "node_modules/\ndist/\n.env\n.DS_Store\ncoverage/\n",
		"python": "__pycache__/\n*.py[cod]\n.venv/\n.env\n.pytest_cache/\n",
	}
	out, ok := templates[kind]
	if !ok {
		out = templates["go"]
	}
	return registry.Output{Stdout: out, ContentType: "text/plain", Meta: map[string]any{"stack": kind}}, nil
}

func conventionalCommit(ctx context.Context, in registry.Input) (registry.Output, error) {
	typ := toolutil.Flag(in, "type", "feat")
	scope := toolutil.Flag(in, "scope", "")
	msg, err := toolutil.ReadText(in)
	if err != nil {
		msg = toolutil.Flag(in, "message", "update")
	}
	msg = strings.TrimSpace(msg)
	head := typ
	if scope != "" {
		head += "(" + scope + ")"
	}
	return registry.Output{Stdout: head + ": " + msg + "\n", ContentType: "text/plain"}, nil
}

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

func keyPairGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	return rsaKeyGenerator(ctx, in)
}

func sshKeyGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return registry.Output{}, err
	}
	der, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return registry.Output{}, err
	}
	priv := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: der})
	pubBytes, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		return registry.Output{}, err
	}
	pub := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubBytes})
	return registry.Output{Stdout: string(priv) + string(pub), ContentType: "text/plain"}, nil
}

func secretGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	n, _ := strconv.Atoi(toolutil.Flag(in, "length", "32"))
	if n < 1 {
		n = 32
	}
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return registry.Output{}, err
	}
	const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	out := make([]byte, n)
	for i := range out {
		out[i] = alphabet[int(b[i])%len(alphabet)]
	}
	return registry.Output{Stdout: string(out) + "\n", ContentType: "text/plain"}, nil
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

func jwtGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	sub := toolutil.Flag(in, "sub", "user")
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none","typ":"JWT"}`))
	payload := base64.RawURLEncoding.EncodeToString([]byte(fmt.Sprintf(`{"sub":%q,"iat":%d}`, sub, time.Now().Unix())))
	return registry.Output{Stdout: header + "." + payload + ".\n", ContentType: "text/plain"}, nil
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

func mustText(in registry.Input) string {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return ""
	}
	return s
}

func semverParser(ctx context.Context, in registry.Input) (registry.Output, error) {
	s := strings.TrimPrefix(strings.TrimSpace(mustText(in)), "v")
	parts := strings.SplitN(s, "-", 2)
	core := strings.Split(parts[0], ".")
	if len(core) < 3 {
		return registry.Output{}, fmt.Errorf("need MAJOR.MINOR.PATCH")
	}
	meta := map[string]any{"major": core[0], "minor": core[1], "patch": core[2]}
	if len(parts) > 1 {
		meta["prerelease"] = parts[1]
	}
	b, _ := json.MarshalIndent(meta, "", "  ")
	return registry.Output{Stdout: string(b) + "\n", ContentType: "application/json", Meta: meta}, nil
}

func semverCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	s := strings.TrimPrefix(strings.TrimSpace(mustText(in)), "v")
	bump := strings.ToLower(toolutil.Flag(in, "bump", "patch"))
	parts := strings.Split(strings.Split(s, "-")[0], ".")
	if len(parts) < 3 {
		return registry.Output{}, fmt.Errorf("need MAJOR.MINOR.PATCH")
	}
	maj, _ := strconv.Atoi(parts[0])
	min, _ := strconv.Atoi(parts[1])
	pat, _ := strconv.Atoi(parts[2])
	switch bump {
	case "major":
		maj++
		min, pat = 0, 0
	case "minor":
		min++
		pat = 0
	default:
		pat++
	}
	out := fmt.Sprintf("%d.%d.%d\n", maj, min, pat)
	return registry.Output{Stdout: out, ContentType: "text/plain"}, nil
}

func cronHelper(ctx context.Context, in registry.Input) (registry.Output, error) {
	expr := strings.TrimSpace(mustText(in))
	if expr == "" {
		expr = toolutil.Flag(in, "expr", "*/5 * * * *")
	}
	parts := strings.Fields(expr)
	if len(parts) != 5 {
		return registry.Output{}, fmt.Errorf("need 5-field cron")
	}
	out := fmt.Sprintf("minute=%s hour=%s dom=%s month=%s dow=%s\n", parts[0], parts[1], parts[2], parts[3], parts[4])
	return registry.Output{Stdout: out, ContentType: "text/plain"}, nil
}

func goldenRatio(ctx context.Context, in registry.Input) (registry.Output, error) {
	s := strings.TrimSpace(mustText(in))
	n := 1.0
	if s != "" {
		var err error
		n, err = strconv.ParseFloat(s, 64)
		if err != nil {
			return registry.Output{}, err
		}
	}
	phi := (1 + math.Sqrt(5)) / 2
	return registry.Output{
		Stdout:      fmt.Sprintf("phi=%g\nn*phi=%g\nn/phi=%g\n", phi, n*phi, n/phi),
		ContentType: "text/plain",
	}, nil
}

func gridCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	cols, _ := strconv.Atoi(toolutil.Flag(in, "columns", "12"))
	gutter, _ := strconv.Atoi(toolutil.Flag(in, "gutter", "16"))
	width, _ := strconv.Atoi(toolutil.Flag(in, "width", "1200"))
	totalGutter := gutter * (cols - 1)
	colW := float64(width-totalGutter) / float64(cols)
	return registry.Output{
		Stdout:      fmt.Sprintf("columns=%d\ncolumn_width=%g\ngutter=%d\nwidth=%d\n", cols, colW, gutter, width),
		ContentType: "text/plain",
	}, nil
}

func morseCode(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	table := map[rune]string{
		'A': ".-", 'B': "-...", 'C': "-.-.", 'D': "-..", 'E': ".", 'F': "..-.", 'G': "--.", 'H': "....",
		'I': "..", 'J': ".---", 'K': "-.-", 'L': ".-..", 'M': "--", 'N': "-.", 'O': "---", 'P': ".--.",
		'Q': "--.-", 'R': ".-.", 'S': "...", 'T': "-", 'U': "..-", 'V': "...-", 'W': ".--", 'X': "-..-",
		'Y': "-.--", 'Z': "--..", '0': "-----", '1': ".----", '2': "..---", '3': "...--", '4': "....-",
		'5': ".....", '6': "-....", '7': "--...", '8': "---..", '9': "----.", ' ': "/",
	}
	mode := strings.ToLower(toolutil.Flag(in, "mode", "encode"))
	if mode == "decode" {
		rev := map[string]rune{}
		for k, v := range table {
			rev[v] = k
		}
		var b strings.Builder
		for _, part := range strings.Fields(s) {
			if r, ok := rev[part]; ok {
				b.WriteRune(r)
			}
		}
		return registry.Output{Stdout: b.String(), ContentType: "text/plain"}, nil
	}
	var parts []string
	for _, r := range strings.ToUpper(s) {
		if m, ok := table[r]; ok {
			parts = append(parts, m)
		}
	}
	return registry.Output{Stdout: strings.Join(parts, " ") + "\n", ContentType: "text/plain"}, nil
}
