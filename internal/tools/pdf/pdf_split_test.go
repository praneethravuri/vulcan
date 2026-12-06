package pdf

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestPublishPDFSplitRollsBackPublishedFiles(t *testing.T) {
	outDir := t.TempDir()
	stageDir := t.TempDir()
	existing := filepath.Join(outDir, "existing.pdf")
	if err := os.WriteFile(existing, []byte("original"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"new.pdf", "existing.pdf"} {
		if err := os.WriteFile(filepath.Join(stageDir, name), []byte("staged"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	keepStage, err := publishPDFSplit(context.Background(), outDir, stageDir, []string{"new.pdf", "existing.pdf", "missing.pdf"})
	if !errors.Is(err, os.ErrNotExist) || keepStage {
		t.Fatalf("retained stage=%v, error=%v, want publication error with successful rollback", keepStage, err)
	}
	if _, err := os.Stat(filepath.Join(outDir, "new.pdf")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("newly published file was not removed: %v", err)
	}
	raw, err := os.ReadFile(existing)
	if err != nil || string(raw) != "original" {
		t.Errorf("original output was not restored: %q, %v", raw, err)
	}
}
