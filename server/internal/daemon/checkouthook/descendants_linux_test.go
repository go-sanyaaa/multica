package checkouthook

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHookRejectsLeakedDescendantPipes(t *testing.T) {
	root := t.TempDir()
	writeHandler(t, root, "sleep 60 &\necho finished\n")
	_, err := Run(t.Context(), root, TaskContext{})
	var failure *Failure
	if !errors.As(err, &failure) || !strings.Contains(failure.Output, "finished") {
		t.Fatalf("expected bounded failure for leaked pipes: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, UnixPath)); err != nil {
		t.Fatal(err)
	}
}
