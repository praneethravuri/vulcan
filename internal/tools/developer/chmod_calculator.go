package developer

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func chmodCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "0o")
	s = strings.TrimPrefix(s, "0O")

	var mode uint32
	switch {
	case looksOctal(s):
		n, err := strconv.ParseUint(s, 8, 32)
		if err != nil {
			return registry.Output{}, fmt.Errorf("invalid octal mode %q", s)
		}
		mode = uint32(n)
	case len(s) == 9 || len(s) == 10:
		rwx := s
		if len(s) == 10 {
			rwx = s[1:]
		}
		m, err := parseRWX(rwx)
		if err != nil {
			return registry.Output{}, err
		}
		mode = m
	default:
		m, err := parseSymbolic(s)
		if err != nil {
			return registry.Output{}, err
		}
		mode = m
	}

	rwx := formatRWX(mode)
	octal := fmt.Sprintf("%03o", mode&0o777)
	out := fmt.Sprintf("symbolic: %s\noctal: %s\n", rwx, octal)
	return registry.Output{
		Stdout:      out,
		ContentType: "text/plain",
		Meta: map[string]any{
			"symbolic": rwx,
			"octal":    octal,
			"mode":     mode & 0o777,
		},
	}, nil
}

func looksOctal(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '7' {
			return false
		}
	}
	return true
}

func parseRWX(s string) (uint32, error) {
	if len(s) != 9 {
		return 0, fmt.Errorf("invalid rwx string %q", s)
	}
	var mode uint32
	bits := []struct {
		ch  byte
		bit uint32
	}{
		{'r', 0o400}, {'w', 0o200}, {'x', 0o100},
		{'r', 0o040}, {'w', 0o020}, {'x', 0o010},
		{'r', 0o004}, {'w', 0o002}, {'x', 0o001},
	}
	for i, b := range bits {
		c := s[i]
		if c == b.ch {
			mode |= b.bit
			continue
		}
		if c == '-' || c == 's' || c == 'S' || c == 't' || c == 'T' {
			if c == 's' || c == 't' {
				mode |= b.bit
			}
			continue
		}
		return 0, fmt.Errorf("invalid rwx char %q at %d", c, i)
	}
	return mode, nil
}

func formatRWX(mode uint32) string {
	chars := []byte{'-', '-', '-', '-', '-', '-', '-', '-', '-'}
	bits := []uint32{0o400, 0o200, 0o100, 0o040, 0o020, 0o010, 0o004, 0o002, 0o001}
	letters := []byte{'r', 'w', 'x', 'r', 'w', 'x', 'r', 'w', 'x'}
	for i, bit := range bits {
		if mode&bit != 0 {
			chars[i] = letters[i]
		}
	}
	return string(chars)
}

func parseSymbolic(s string) (uint32, error) {
	parts := strings.Split(s, ",")
	var mode uint32
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		who, rest, ok := strings.Cut(part, "=")
		if !ok {
			who, rest, ok = strings.Cut(part, "+")
			if !ok {
				return 0, fmt.Errorf("invalid symbolic mode %q", s)
			}
		}
		var mask uint32
		if who == "" || who == "a" {
			mask = 0o777
		} else {
			for _, c := range who {
				switch c {
				case 'u':
					mask |= 0o700
				case 'g':
					mask |= 0o070
				case 'o':
					mask |= 0o007
				default:
					return 0, fmt.Errorf("invalid symbolic who %q", who)
				}
			}
		}
		var bits uint32
		for _, c := range rest {
			switch c {
			case 'r':
				bits |= 0o444
			case 'w':
				bits |= 0o222
			case 'x':
				bits |= 0o111
			case '-':
			default:
				return 0, fmt.Errorf("invalid symbolic perm %q", rest)
			}
		}
		mode |= bits & mask
	}
	if mode == 0 && s != "" && !strings.ContainsAny(s, "rwx") {
		return 0, fmt.Errorf("invalid mode %q", s)
	}
	return mode, nil
}
