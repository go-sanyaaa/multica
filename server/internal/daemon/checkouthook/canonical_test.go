package checkouthook

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPendingReceiptSurvivesSymlinkedParent(t *testing.T) {
	unixOnly(t)
	parent, receipts := t.TempDir(), t.TempDir()
	alias := filepath.Join(t.TempDir(), "alias")
	if err := os.Symlink(parent, alias); err != nil {
		t.Fatal(err)
	}
	checkout := filepath.Join(alias, "new-checkout")
	if err := SaveState(receipts, State{Version: 1, CheckoutPath: checkout, Generation: "one", TaskID: "old", Status: "pending"}); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(checkout, 0o700); err != nil {
		t.Fatal(err)
	}
	real, err := filepath.EvalSymlinks(checkout)
	if err != nil {
		t.Fatal(err)
	}
	state, err := LoadState(receipts, real)
	if err != nil || state == nil || state.Status != "pending" {
		t.Fatalf("state=%+v err=%v", state, err)
	}
	writeHandler(t, checkout, "echo ready > ready\n")
	if err := Prepare(t.Context(), receipts, checkout, false, TaskContext{TaskID: "new"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(real, "ready")); err != nil {
		t.Fatal(err)
	}
}
