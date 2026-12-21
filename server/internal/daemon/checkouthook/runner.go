// Package checkouthook executes repository-owned checkout lifecycle handlers.
// Callers own checkout locking, lifecycle persistence and terminal task reporting.
package checkouthook

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/multica-ai/multica/server/internal/daemon/processtree"
	"github.com/multica-ai/multica/server/pkg/redact"
)

const (
	Capability  = "checkout-hook-v1"
	UnixPath    = ".multica/hooks/after-checkout.sh"
	WindowsPath = ".multica/hooks/after-checkout.ps1"
	Timeout     = 2 * time.Minute
	OutputLimit = 64 << 10
)

// Present reports whether either platform declares a hook, including a malformed
// declaration that must not silently be treated as absent.
func Present(root string) bool {
	for _, path := range []string{UnixPath, WindowsPath} {
		if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(path))); !os.IsNotExist(err) {
			return true
		}
	}
	return false
}

// TaskContext contains only non-credential metadata from the authenticated task.
// Issue fields must be empty for a run without an issue.
type TaskContext struct {
	WorkspaceID     string
	AgentID         string
	AgentName       string
	TaskID          string
	IssueID         string
	IssueIdentifier string
}

// Environment deliberately does not inherit arbitrary runtime variables. A
// filtered environment is not a sandbox: repository code still runs as the host
// user and can access files that user can read.
func Environment(base []string, task TaskContext) []string {
	allowed := map[string]bool{
		"PATH": true, "HOME": true, "USERPROFILE": true, "SYSTEMROOT": true,
		"WINDIR": true, "COMSPEC": true, "PATHEXT": true, "TMPDIR": true,
		"TMP": true, "TEMP": true, "LANG": true, "LC_ALL": true,
	}
	values := map[string]string{}
	for _, entry := range base {
		key, value, ok := strings.Cut(entry, "=")
		if !ok || !allowed[strings.ToUpper(key)] {
			continue
		}
		// Windows environment keys are case insensitive.
		if runtime.GOOS == "windows" {
			key = strings.ToUpper(key)
		}
		values[key] = value
	}
	values["MULTICA_WORKSPACE_ID"] = task.WorkspaceID
	values["MULTICA_AGENT_ID"] = task.AgentID
	values["MULTICA_AGENT_NAME"] = task.AgentName
	values["MULTICA_TASK_ID"] = task.TaskID
	if task.IssueID != "" {
		values["MULTICA_ISSUE_ID"] = task.IssueID
		values["MULTICA_ISSUE_IDENTIFIER"] = task.IssueIdentifier
	}
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	env := make([]string, 0, len(keys))
	for _, key := range keys {
		env = append(env, key+"="+values[key])
	}
	return env
}

// Failure is distinct from external cancellation and from agent failures.
type Failure struct {
	Path     string
	ExitCode int
	TimedOut bool
	Output   string
	Cause    error
}

func (e *Failure) Error() string {
	message := fmt.Sprintf("checkout hook %s failed: %s", e.Path, redact.Text(e.Cause.Error()))
	if e.TimedOut {
		message = fmt.Sprintf("checkout hook %s timed out", e.Path)
	}
	if e.Output != "" {
		message += "\n" + e.Output
	}
	return message
}
func (e *Failure) Unwrap() error { return e.Cause }

type Result struct {
	Skipped bool
	Output  string
}

// Run waits for the platform handler. A missing handler on both platforms is a
// successful skip, not an error. Never call this while holding a shared Git lock.
func Run(ctx context.Context, root string, task TaskContext) (Result, error) {
	return run(ctx, root, task, Timeout)
}

func run(ctx context.Context, root string, task TaskContext, timeout time.Duration) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, context.Cause(ctx)
	}
	root, err := filepath.Abs(root)
	if err != nil {
		return Result{}, err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return Result{}, err
	}
	path, other := UnixPath, WindowsPath
	if runtime.GOOS == "windows" {
		path, other = WindowsPath, UnixPath
	}
	full, exists, err := handler(root, path)
	if err != nil {
		return Result{}, &Failure{Path: path, ExitCode: -1, Cause: err}
	}
	if !exists {
		_, otherExists, otherErr := handler(root, other)
		if otherErr != nil {
			return Result{}, &Failure{Path: other, ExitCode: -1, Cause: otherErr}
		}
		if otherExists {
			return Result{}, &Failure{Path: other, ExitCode: -1, Cause: errors.New("handler is for a different operating system")}
		}
		return Result{Skipped: true}, nil
	}
	hookCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd, err := command(hookCtx, full)
	if err != nil {
		return Result{}, &Failure{Path: path, ExitCode: -1, Cause: err}
	}
	cmd.Dir = root
	cmd.Env = Environment(os.Environ(), task)
	var output tailBuffer
	cmd.Stdout, cmd.Stderr = &output, &output
	// A leaked pipe must not indefinitely extend the operation's deadline.
	cmd.WaitDelay = time.Second
	err = processtree.Run(hookCtx, cmd, time.Second)
	text := redact.Text(output.String())
	if ctx.Err() != nil {
		return Result{}, context.Cause(ctx)
	}
	if err != nil {
		code := -1
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			code = exit.ExitCode()
		}
		return Result{}, &Failure{Path: path, ExitCode: code, TimedOut: hookCtx.Err() != nil, Output: text, Cause: err}
	}
	return Result{Output: text}, nil
}

func handler(root, relative string) (string, bool, error) {
	path := filepath.Join(root, filepath.FromSlash(relative))
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", false, err
	}
	rel, err := filepath.Rel(root, resolved)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", false, errors.New("handler resolves outside checkout")
	}
	if info.Mode()&os.ModeSymlink != 0 {
		info, err = os.Stat(resolved)
		if err != nil {
			return "", false, err
		}
	}
	if !info.Mode().IsRegular() {
		return "", false, errors.New("handler is not a regular file")
	}
	return resolved, true, nil
}

// stdout and stderr can arrive concurrently. Retain only a bounded diagnostic
// tail; callers must never persist the raw unredacted bytes.
type tailBuffer struct {
	mu   sync.Mutex
	data []byte
}

func (b *tailBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	n := len(p)
	if len(p) >= OutputLimit {
		b.data = append(b.data[:0], p[len(p)-OutputLimit:]...)
	} else {
		if excess := len(b.data) + len(p) - OutputLimit; excess > 0 {
			b.data = b.data[excess:]
		}
		b.data = append(b.data, p...)
	}
	return n, nil
}
func (b *tailBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return strings.ToValidUTF8(string(b.data), "")
}
