package developer

import (
	"context"
	"fmt"
	"net"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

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
		if sInt&bit != 0 || sInt+bit-1 >= eInt {
			break
		}
		mask--
	}
	out := fmt.Sprintf("%d.%d.%d.%d/%d\n", start[0], start[1], start[2], start[3], mask)
	return registry.Output{Stdout: out, ContentType: "text/plain"}, nil
}
