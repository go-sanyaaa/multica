package checkouthook

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestLifecycleReuseAndRetry(t *testing.T) {
	unixOnly(t)
	root, stateDir := t.TempDir(), t.TempDir()
	writeHandler(t, root, "echo run >> calls\nexit 2\n")
	task := TaskContext{TaskID: "one"}
	if err := Prepare(t.Context(), stateDir, root, true, task); err == nil {
		t.Fatal("expected failure")
	}
	writeHandler(t, root, "echo run >> calls\n")
	if err := Prepare(t.Context(), stateDir, root, false, task); err == nil {
		t.Fatal("same-task duplicate retried failure")
	}
	task.TaskID = "two"
	if err := Prepare(t.Context(), stateDir, root, false, task); err != nil {
		t.Fatal(err)
	}
	if err := Prepare(t.Context(), stateDir, root, false, task); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, "calls"))
	if err != nil || string(data) != "run\nrun\n" {
		t.Fatalf("calls=%q err=%v", data, err)
	}
}

func TestLegacyReadyCheckoutDoesNotRunHook(t *testing.T) {
	unixOnly(t)
	root := t.TempDir()
	writeHandler(t, root, "exit 9\n")
	if err := Prepare(t.Context(), t.TempDir(), root, false, TaskContext{TaskID: "task"}); err != nil {
		t.Fatal(err)
	}
}

func TestCoordinatorCancellationAndRelease(t *testing.T) {
	var c Coordinator
	release, err := c.Acquire(t.Context(), "same")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := c.Acquire(ctx, "same"); err == nil {
		t.Fatal("wait not cancelled")
	}
	other, err := c.Acquire(t.Context(), "other")
	if err != nil {
		t.Fatal(err)
	}
	other()
	release()
	release()
	if len(c.locks) != 0 {
		t.Fatal("locks leaked")
	}
}
