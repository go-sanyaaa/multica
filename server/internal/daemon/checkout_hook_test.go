package daemon

import (
	"context"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/multica-ai/multica/server/internal/daemon/checkouthook"
)

func TestRepoCheckoutLifecycleHook(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix hook fixture")
	}
	for _, mode := range repoCheckoutModes {
		t.Run(mode.name, func(t *testing.T) {
			for _, fail := range []bool{false, true} {
				t.Run(map[bool]string{false: "success", true: "failure"}[fail], func(t *testing.T) {
					source := createDaemonTestRepo(t)
					path := filepath.Join(source, checkouthook.UnixPath)
					if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
						t.Fatal(err)
					}
					script := "echo \"$MULTICA_ISSUE_IDENTIFIER\" >> calls\n"
					if fail {
						script += "exit 17\n"
					}
					if err := os.WriteFile(path, []byte(script), 0o600); err != nil {
						t.Fatal(err)
					}
					for _, args := range [][]string{{"add", "."}, {"-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "-m", "add hook"}} {
						cmd := exec.Command("git", append([]string{"-C", source}, args...)...)
						if out, err := cmd.CombinedOutput(); err != nil {
							t.Fatalf("git: %s %v", out, err)
						}
					}
					h := newRepoCheckoutHarness(t, mode.isolated, source)
					var reported error
					h.d.registerActiveRepoCheckoutTask("mat_repo_checkout_test", activeRepoCheckoutTask{
						WorkspaceID: "ws-1", TaskID: "task-1", AgentName: "Test Agent", WorkDir: h.root,
						IssueID: "issue", IssueIdentifier: "TEST-14", HookCapability: checkouthook.Capability,
						HookFailure: func(err error) { reported = err },
					})
					status, result, body := h.checkout(t, source, h.root, false)
					if fail {
						if status != http.StatusUnprocessableEntity || reported == nil {
							t.Fatalf("status=%d error=%v body=%s", status, reported, body)
						}
					} else {
						if status != http.StatusOK || reported != nil {
							t.Fatalf("status=%d error=%v body=%s", status, reported, body)
						}
						if status, _, body = h.checkout(t, source, h.root, false); status != http.StatusOK {
							t.Fatal(body)
						}
						data, err := os.ReadFile(filepath.Join(result.Path, "calls"))
						if err != nil || strings.TrimSpace(string(data)) != "TEST-14" {
							t.Fatalf("calls=%q err=%v", data, err)
						}
					}
					if !fail {
						// A hook appearing in an existing checkout must not bypass
						// the explicit old-server compatibility guard.
						h.d.registerActiveRepoCheckoutTask("mat_repo_checkout_test", activeRepoCheckoutTask{
							WorkspaceID: "ws-1", TaskID: "task-1", WorkDir: h.root,
							HookFailure: func(err error) { reported = err },
						})
						status, _, _ = h.checkout(t, source, h.root, false)
						if status != http.StatusPreconditionFailed || reported == nil {
							t.Fatalf("missing capability: status=%d reported=%v", status, reported)
						}
					}
				})
			}
		})
	}
}

func TestRepoCheckoutHookExternalCancellation(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix fixture")
	}
	source := createDaemonTestRepo(t)
	h := newRepoCheckoutHarness(t, false, source)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	var reported error
	h.d.registerActiveRepoCheckoutTask("mat_repo_checkout_test", activeRepoCheckoutTask{
		WorkspaceID: "ws-1", TaskID: "task-1", WorkDir: h.root,
		HookCapability: checkouthook.Capability, HookContext: ctx,
		HookFailure: func(err error) { reported = err },
	})
	status, _, _ := h.checkout(t, source, h.root, false)
	if status != http.StatusUnprocessableEntity || reported != nil {
		t.Fatalf("status=%d reported=%v", status, reported)
	}
}
