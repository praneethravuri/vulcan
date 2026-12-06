package developer

import (
	"context"
	"fmt"
	"net"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func ipv6Calculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	s = strings.TrimSpace(s)
	var (
		ip      net.IP
		network *net.IPNet
	)
	if strings.Contains(s, "/") {
		ip, network, err = net.ParseCIDR(s)
		if err != nil || ip.To4() != nil {
			return registry.Output{}, fmt.Errorf("need IPv6 address")
		}
	} else {
		ip = net.ParseIP(s)
		if ip == nil || ip.To4() != nil {
			return registry.Output{}, fmt.Errorf("need IPv6 address")
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "canonical: %s\nexpanded: %s\n", ip.String(), expandIPv6(ip))
	if network != nil {
		ones, bits := network.Mask.Size()
		fmt.Fprintf(&b, "prefix: /%d\nnetwork: %s\nhost_bits: %d\n", ones, network.String(), bits-ones)
	}
	return registry.Output{Stdout: b.String(), ContentType: "text/plain"}, nil
}

func expandIPv6(ip net.IP) string {
	ip = ip.To16()
	parts := make([]string, 8)
	for i := 0; i < 8; i++ {
		parts[i] = fmt.Sprintf("%04x", uint16(ip[i*2])<<8|uint16(ip[i*2+1]))
	}
	return strings.Join(parts, ":")
}
