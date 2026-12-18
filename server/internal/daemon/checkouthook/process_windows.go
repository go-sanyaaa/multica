//go:build windows

package checkouthook

import (
	"context"
	"os/exec"
)

func command(_ context.Context, path string) (*exec.Cmd, error) {
	interpreter, err := exec.LookPath("pwsh")
	if err != nil {
		interpreter, err = exec.LookPath("powershell")
	}
	if err != nil {
		return nil, err
	}
	return exec.Command(interpreter, "-NoLogo", "-NoProfile", "-NonInteractive", "-File", path), nil
}
