package developer

import (
	"context"
	"fmt"
	"net"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func subnetCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	s = strings.TrimSpace(s)
	ip, ipNet, err := net.ParseCIDR(s)
	if err != nil {
		return registry.Output{}, fmt.Errorf("invalid CIDR %q: %w", s, err)
	}
	if ip.To4() == nil {
		return registry.Output{}, fmt.Errorf("only IPv4 CIDR supported")
	}
	network := ipNet.IP.To4()
	mask := net.IP(ipNet.Mask).To4()
	broadcast := make(net.IP, 4)
	for i := 0; i < 4; i++ {
		broadcast[i] = network[i] | ^mask[i]
	}
	ones, bits := ipNet.Mask.Size()
	var hosts uint64
	if bits-ones >= 2 {
		hosts = (uint64(1) << uint(bits-ones)) - 2
	} else if bits == ones {
		hosts = 1
	} else {
		hosts = 0
	}
	out := fmt.Sprintf("network: %s\nbroadcast: %s\nmask: %s\nprefix: %d\nhosts: %d\nip: %s\n",
		network.String(), broadcast.String(), mask.String(), ones, hosts, ip.String())
	return registry.Output{
		Stdout:      out,
		ContentType: "text/plain",
		Meta: map[string]any{
			"network":   network.String(),
			"broadcast": broadcast.String(),
			"mask":      mask.String(),
			"prefix":    ones,
			"hosts":     hosts,
			"ip":        ip.String(),
		},
	}, nil
}
