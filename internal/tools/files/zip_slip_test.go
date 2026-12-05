package files

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSafeExtractPath(t *testing.T) {
	root := t.TempDir()
	ok, err := safeExtractPath(root, "dir/file.txt")
	if err != nil {
		t.Fatal(err)
	}
	wantPrefix := filepath.Clean(root) + string(os.PathSeparator)
	if !strings.HasPrefix(ok, wantPrefix) {
		t.Fatalf("dest=%q not under %q", ok, wantPrefix)
	}
	for _, entry := range []string{"../x", "a/../../x", "/etc/passwd", `\windows\system32`} {
		if _, err := safeExtractPath(root, entry); err == nil {
			t.Fatalf("expected reject for %q", entry)
		}
	}
}
