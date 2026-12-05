package developer

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

var (
	uaBrowserRe = regexp.MustCompile(`(?i)(Edg|Edge|OPR|Opera|Chrome|Firefox|Safari|MSIE|Trident)/([0-9.]+)`)
	uaOSRe      = regexp.MustCompile(`(?i)\(([^)]+)\)`)
)

func userAgent(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	s = strings.TrimSpace(s)
	if s == "" {
		return registry.Output{}, fmt.Errorf("empty input")
	}

	browser, version := "unknown", ""
	matches := uaBrowserRe.FindAllStringSubmatch(s, -1)
	if len(matches) > 0 {
		pick := matches[len(matches)-1]
		if strings.Contains(strings.ToLower(s), "edg/") {
			for _, m := range matches {
				if strings.EqualFold(m[1], "Edg") || strings.EqualFold(m[1], "Edge") {
					pick = m
					break
				}
			}
		} else if strings.Contains(strings.ToLower(s), "opr/") || strings.Contains(strings.ToLower(s), "opera/") {
			for _, m := range matches {
				if strings.EqualFold(m[1], "OPR") || strings.EqualFold(m[1], "Opera") {
					pick = m
					break
				}
			}
		} else if strings.Contains(strings.ToLower(s), "chrome/") && !strings.Contains(strings.ToLower(s), "edg/") {
			for _, m := range matches {
				if strings.EqualFold(m[1], "Chrome") {
					pick = m
					break
				}
			}
		}
		browser = normalizeBrowser(pick[1])
		version = pick[2]
	}

	osName := "unknown"
	if m := uaOSRe.FindStringSubmatch(s); len(m) > 1 {
		osName = summarizeOS(m[1])
	}

	mobile := strings.Contains(strings.ToLower(s), "mobile") || strings.Contains(strings.ToLower(s), "android")
	out := fmt.Sprintf("browser: %s\nversion: %s\nos: %s\nmobile: %t\n", browser, version, osName, mobile)
	return registry.Output{
		Stdout:      out,
		ContentType: "text/plain",
		Meta: map[string]any{
			"browser": browser,
			"version": version,
			"os":      osName,
			"mobile":  mobile,
		},
	}, nil
}

func normalizeBrowser(name string) string {
	switch strings.ToLower(name) {
	case "edg", "edge":
		return "Edge"
	case "opr", "opera":
		return "Opera"
	case "msie", "trident":
		return "IE"
	case "chrome":
		return "Chrome"
	case "firefox":
		return "Firefox"
	case "safari":
		return "Safari"
	default:
		if name == "" {
			return "unknown"
		}
		return strings.ToUpper(name[:1]) + strings.ToLower(name[1:])
	}
}

func summarizeOS(raw string) string {
	low := strings.ToLower(raw)
	switch {
	case strings.Contains(low, "windows"):
		return "Windows"
	case strings.Contains(low, "android"):
		return "Android"
	case strings.Contains(low, "iphone"), strings.Contains(low, "ipad"), strings.Contains(low, "ios"):
		return "iOS"
	case strings.Contains(low, "mac os"), strings.Contains(low, "macintosh"):
		return "macOS"
	case strings.Contains(low, "linux"):
		return "Linux"
	default:
		parts := strings.Split(raw, ";")
		return strings.TrimSpace(parts[0])
	}
}
