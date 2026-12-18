//go:build !windows

package checkouthook

import (
	"context"
	"os/exec"
)

func command(_ context.Context, path string) (*exec.Cmd, error) {
	return exec.Command("/bin/sh", path), nil
}
