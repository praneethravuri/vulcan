package developer

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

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
