package data

import (
	"context"
	"fmt"
	"strings"

	jsonpatch "github.com/evanphx/json-patch/v5"
	"github.com/praneethravuri/vulcan/internal/registry"
)

func jsonPatch(ctx context.Context, in registry.Input) (registry.Output, error) {
	doc, patchText, err := readDocAndPatch(in)
	if err != nil {
		return registry.Output{}, err
	}
	out, err := applyJSONPatch(doc, patchText)
	if err != nil {
		return registry.Output{}, err
	}
	return registry.Output{Stdout: out, ContentType: "application/json"}, nil
}

func readDocAndPatch(in registry.Input) (string, string, error) {
	stdin, err := readStdin(in)
	if err != nil {
		return "", "", err
	}
	switch {
	case len(in.Args) == 2:
		return in.Args[0], in.Args[1], nil
	case strings.TrimSpace(stdin) != "" && len(in.Args) == 1:
		return stdin, in.Args[0], nil
	default:
		return "", "", fmt.Errorf("json-patch requires a document and a patch")
	}
}

func applyJSONPatch(doc, patchText string) (string, error) {
	if _, err := decodeJSONStrict(doc); err != nil {
		return "", fmt.Errorf("document: %w", err)
	}
	if _, err := decodeJSONStrict(patchText); err != nil {
		return "", fmt.Errorf("patch: %w", err)
	}
	patch, err := jsonpatch.DecodePatch([]byte(patchText))
	if err != nil {
		return "", fmt.Errorf("invalid json patch: %w", err)
	}
	opts := jsonpatch.NewApplyOptions()
	opts.SupportNegativeIndices = false
	opts.EscapeHTML = false
	raw := []byte(doc)
	out, err := patch.ApplyIndentWithOptions(raw, "  ", opts)
	if err != nil {
		return "", fmt.Errorf("json patch %s", jsonPatchFailure(raw, patch, opts, err))
	}
	if len(out) == 0 || out[len(out)-1] != '\n' {
		out = append(out, '\n')
	}
	return string(out), nil
}

func jsonPatchFailure(doc []byte, patch jsonpatch.Patch, opts *jsonpatch.ApplyOptions, fallback error) string {
	for i := range patch {
		if _, err := patch[:i+1].ApplyWithOptions(doc, opts); err != nil {
			return fmt.Sprintf("op %d: %s", i, err.Error())
		}
	}
	return fallback.Error()
}
