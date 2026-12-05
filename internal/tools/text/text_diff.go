package text

import (
	"context"
	"fmt"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
)

func textDiff(ctx context.Context, in registry.Input) (registry.Output, error) {
	if len(in.Args) != 2 {
		return registry.Output{}, fmt.Errorf("text-diff requires exactly two arguments")
	}
	a := splitLines(in.Args[0])
	b := splitLines(in.Args[1])
	edits := lcsDiff(a, b)
	var out strings.Builder
	out.WriteString("--- a\n+++ b\n")
	for _, e := range edits {
		switch e.op {
		case diffEqual:
			out.WriteString(" " + e.line + "\n")
		case diffDelete:
			out.WriteString("-" + e.line + "\n")
		case diffInsert:
			out.WriteString("+" + e.line + "\n")
		}
	}
	return registry.Output{
		Stdout:      out.String(),
		ContentType: "text/plain",
		Meta:        map[string]any{"edits": len(edits)},
	}, nil
}

func splitLines(s string) []string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	if s == "" {
		return nil
	}
	parts := strings.Split(s, "\n")
	if len(parts) > 0 && parts[len(parts)-1] == "" {
		parts = parts[:len(parts)-1]
	}
	return parts
}

type diffOp int

const (
	diffEqual diffOp = iota
	diffDelete
	diffInsert
)

type diffEdit struct {
	op   diffOp
	line string
}

func lcsDiff(a, b []string) []diffEdit {
	n, m := len(a), len(b)
	dp := make([][]int, n+1)
	for i := range dp {
		dp[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if a[i] == b[j] {
				dp[i][j] = dp[i+1][j+1] + 1
			} else if dp[i+1][j] >= dp[i][j+1] {
				dp[i][j] = dp[i+1][j]
			} else {
				dp[i][j] = dp[i][j+1]
			}
		}
	}
	var edits []diffEdit
	i, j := 0, 0
	for i < n && j < m {
		if a[i] == b[j] {
			edits = append(edits, diffEdit{op: diffEqual, line: a[i]})
			i++
			j++
			continue
		}
		if dp[i+1][j] >= dp[i][j+1] {
			edits = append(edits, diffEdit{op: diffDelete, line: a[i]})
			i++
		} else {
			edits = append(edits, diffEdit{op: diffInsert, line: b[j]})
			j++
		}
	}
	for ; i < n; i++ {
		edits = append(edits, diffEdit{op: diffDelete, line: a[i]})
	}
	for ; j < m; j++ {
		edits = append(edits, diffEdit{op: diffInsert, line: b[j]})
	}
	return edits
}
