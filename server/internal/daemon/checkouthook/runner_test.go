package checkouthook

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/multica-ai/multica/server/internal/daemon/localenv"
)

func TestEnvironmentInheritsAndOverlaysTaskContext(t *testing.T) {
	env := strings.Join(Environment([]string{
		"PATH=/tools", "HOME=/home/user", "MULTICA_TOKEN=secret", "MULTICA_TASK_ID=forged",
		"GIT_ASKPASS=/secret", "API_KEY=private", "MULTICA_ISSUE_ID=stale",
	}, TaskContext{TaskID: "run", WorkspaceID: "workspace", AgentID: "agent", AgentName: "Builder"}), "\n")
	for _, value := range []string{"PATH=/tools", "HOME=/home/user", "MULTICA_TOKEN=secret", "GIT_ASKPASS=/secret", "API_KEY=private", "MULTICA_TASK_ID=run", "MULTICA_WORKSPACE_ID=workspace", "MULTICA_AGENT_NAME=Builder"} {
		if !strings.Contains(env, value) {
			t.Errorf("missing %q", value)
		}
	}
	if strings.Contains(env, "MULTICA_TASK_ID=forged") || strings.Contains(env, "MULTICA_ISSUE_") {
		t.Errorf("task-owned environment was not overlaid: %s", env)
	}
	issueEnv := strings.Join(Environment(nil, TaskContext{IssueID: "uuid", IssueIdentifier: "TEST-14"}), "\n")
	if !strings.Contains(issueEnv, "MULTICA_ISSUE_ID=uuid") || !strings.Contains(issueEnv, "MULTICA_ISSUE_IDENTIFIER=TEST-14") {
		t.Fatal("missing issue context")
	}
}

func writeHandler(t *testing.T, root, script string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(UnixPath))
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	// No executable bit: the interpreter must accept a versioned plain file.
	if err := os.WriteFile(path, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
}

func unixOnly(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("shell fixture requires Unix")
	}
}

func TestAbsentHandler(t *testing.T) {
	result, err := Run(t.Context(), t.TempDir(), TaskContext{})
	if err != nil || !result.Skipped {
		t.Fatalf("result=%+v err=%v", result, err)
	}
}

func TestHandlerContextAndConfig(t *testing.T) {
	unixOnly(t)
	root := filepath.Join(t.TempDir(), "checkout with spaces")
	writeHandler(t, root, `
test -z "${MULTICA_TOKEN+x}" || exit 12
test "$MULTICA_ISSUE_IDENTIFIER" = TEST-14 || exit 13
test ! -e unexpected || exit 14
printf '[environments.web]\nstart = "echo ready"\n' > .multica/environments.toml
printf '%s' "$PWD"
`)
	t.Setenv("MULTICA_TOKEN", "do-not-inherit")
	result, err := Run(t.Context(), root, TaskContext{IssueID: "issue", IssueIdentifier: "TEST-14"})
	if err != nil {
		t.Fatal(err)
	}
	resolved, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	if result.Output != resolved {
		t.Fatalf("cwd=%q want %q", result.Output, resolved)
	}
	if _, err := os.Stat(filepath.Join(root, ".multica", "environments.toml")); err != nil {
		t.Fatal(err)
	}
	config, err := localenv.FindConfig(root, root)
	if err != nil || config.Environments["web"].Start != "echo ready" {
		t.Fatalf("existing environment loader: config=%+v err=%v", config, err)
	}
}

func TestNonzeroExit(t *testing.T) {
	unixOnly(t)
	root := t.TempDir()
	writeHandler(t, root, "echo failure >&2\nexit 23\n")
	_, err := Run(t.Context(), root, TaskContext{})
	var failure *Failure
	if !errors.As(err, &failure) || failure.ExitCode != 23 || failure.TimedOut || !strings.Contains(failure.Output, "failure") {
		t.Fatalf("err=%v", err)
	}
}

func TestTimeoutAndExternalCancellation(t *testing.T) {
	unixOnly(t)
	root := t.TempDir()
	writeHandler(t, root, "sleep 30\n")
	_, err := run(t.Context(), root, TaskContext{}, 30*time.Millisecond)
	var failure *Failure
	if !errors.As(err, &failure) || !failure.TimedOut {
		t.Fatalf("expected hook timeout: %v", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err = Run(ctx, root, TaskContext{})
	if !errors.Is(err, context.Canceled) || errors.As(err, &failure) {
		t.Fatalf("external cancellation relabelled: %v", err)
	}
}

func TestRejectEscapingHandler(t *testing.T) {
	unixOnly(t)
	root, outside := t.TempDir(), t.TempDir()
	writeHandler(t, outside, "exit 0\n")
	if err := os.Symlink(filepath.Join(outside, ".multica"), filepath.Join(root, ".multica")); err != nil {
		t.Fatal(err)
	}
	_, err := Run(t.Context(), root, TaskContext{})
	if err == nil || !strings.Contains(err.Error(), "outside checkout") {
		t.Fatalf("err=%v", err)
	}
}

func TestRejectDirectoryAndWrongPlatform(t *testing.T) {
	unixOnly(t)
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, UnixPath), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(t.Context(), root, TaskContext{}); err == nil {
		t.Fatal("directory treated as handler")
	}
	other := t.TempDir()
	path := filepath.Join(other, WindowsPath)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("exit 0"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(t.Context(), other, TaskContext{}); err == nil {
		t.Fatal("wrong platform silently skipped")
	}
}

func TestBoundedOutput(t *testing.T) {
	var buffer tailBuffer
	input := strings.Repeat("x", OutputLimit*2) + "end"
	if n, err := buffer.Write([]byte(input)); n != len(input) || err != nil {
		t.Fatal(n, err)
	}
	if got := buffer.String(); len(got) != OutputLimit || !strings.HasSuffix(got, "end") {
		t.Fatal("incorrect tail")
	}
}
