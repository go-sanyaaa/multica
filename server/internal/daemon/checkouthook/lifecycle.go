package checkouthook

import (
	"context"
	"errors"
	"path/filepath"
	"sync"

	"github.com/google/uuid"
)

// Coordinator serializes an entire checkout operation, including its handler,
// independently of the shared repository-cache lock. Keep one per daemon.
type Coordinator struct {
	mu    sync.Mutex
	locks map[string]*checkoutLock
}

type checkoutLock struct {
	gate chan struct{}
	refs int
}

func (c *Coordinator) Acquire(ctx context.Context, key string) (func(), error) {
	c.mu.Lock()
	if c.locks == nil {
		c.locks = make(map[string]*checkoutLock)
	}
	lock := c.locks[key]
	if lock == nil {
		lock = &checkoutLock{gate: make(chan struct{}, 1)}
		c.locks[key] = lock
	}
	lock.refs++
	c.mu.Unlock()
	drop := func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		lock.refs--
		if lock.refs == 0 {
			delete(c.locks, key)
		}
	}
	select {
	case lock.gate <- struct{}{}:
		if err := ctx.Err(); err != nil {
			<-lock.gate
			drop()
			return nil, context.Cause(ctx)
		}
		var once sync.Once
		return func() { once.Do(func() { <-lock.gate; drop() }) }, nil
	case <-ctx.Done():
		drop()
		return nil, context.Cause(ctx)
	}
}

// Prepare runs under the caller's checkout lock, after Git has released its
// shared cache lock. A new task is an explicit retry of unfinished preparation;
// duplicate requests by the same task cannot rerun a failed handler.
func Prepare(ctx context.Context, stateDir, root string, created bool, task TaskContext) error {
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}
	root, err = filepath.Abs(root)
	if err != nil {
		return err
	}
	state, err := LoadState(stateDir, root)
	if err != nil {
		return &Failure{Path: UnixPath, ExitCode: -1, Cause: err}
	}
	if !created {
		if state == nil || state.Status == "succeeded" {
			return nil
		}
		if state.TaskID == task.TaskID {
			message := state.Error
			if message == "" {
				message = "checkout preparation was interrupted; retry the task"
			}
			return &Failure{Path: UnixPath, ExitCode: -1, Cause: errors.New(message)}
		}
	}
	if state == nil || created {
		state = &State{Version: 1, CheckoutPath: root, Generation: uuid.NewString()}
	}
	state.TaskID, state.Status, state.Error = task.TaskID, "pending", ""
	if err := SaveState(stateDir, *state); err != nil {
		return &Failure{Path: UnixPath, ExitCode: -1, Cause: err}
	}
	_, runErr := Run(ctx, root, task)
	if ctx.Err() != nil {
		return context.Cause(ctx)
	}
	state.Status = "succeeded"
	if runErr != nil {
		state.Status, state.Error = "failed", runErr.Error()
	}
	if err := SaveState(stateDir, *state); err != nil {
		return &Failure{Path: UnixPath, ExitCode: -1, Cause: err}
	}
	return runErr
}
