package developer

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"strings"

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

func mustText(in registry.Input) string {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return ""
	}
	return s
}
