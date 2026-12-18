package checkouthook

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStateRoundTrip(t *testing.T) {
	dir, checkout := t.TempDir(), t.TempDir()
	state, err := LoadState(dir, checkout)
	if err != nil || state != nil {
		t.Fatal(state, err)
	}
	for _, status := range []string{"pending", "failed", "succeeded"} {
		want := State{Version: 1, CheckoutPath: checkout, Generation: "generation-1", TaskID: "task-1", Status: status}
		if err := SaveState(dir, want); err != nil {
			t.Fatal(err)
		}
		got, err := LoadState(dir, checkout)
		if err != nil || got == nil || *got != want {
			t.Fatalf("got=%+v err=%v", got, err)
		}
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 1 {
		t.Fatalf("temporary receipts leaked: %v %v", files, err)
	}
}

func TestStateRejectsCorruption(t *testing.T) {
	dir, checkout := t.TempDir(), t.TempDir()
	for _, data := range []string{`{`, `{}`, `{"version":2}`, `{"version":1,"status":"ready"}`} {
		if err := os.WriteFile(statePath(dir, checkout), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadState(dir, checkout); err == nil {
			t.Fatalf("accepted %s", data)
		}
	}
	if err := SaveState(dir, State{Version: 1, CheckoutPath: filepath.Join(checkout, "child"), Generation: "g", TaskID: "t", Status: "pending"}); err != nil {
		t.Fatal(err)
	}
}
