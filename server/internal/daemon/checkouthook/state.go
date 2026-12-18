package checkouthook

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// State is a readiness receipt, never proof that a repository is trusted.
// Callers must serialize reads and writes with the checkout's lifecycle lock.
type State struct {
	Version      int    `json:"version"`
	CheckoutPath string `json:"checkout_path"`
	Generation   string `json:"generation"`
	TaskID       string `json:"task_id"`
	Status       string `json:"status"`
	Error        string `json:"error,omitempty"`
}

func statePath(dir, checkout string) string {
	hash := sha256.Sum256([]byte(checkout))
	return filepath.Join(dir, hex.EncodeToString(hash[:])+".json")
}

// CanonicalPath resolves existing ancestors as well as a not-yet-created leaf.
// Pending receipts written before Git creates the directory must use the same
// identity as readiness checks after creation (notably on macOS /var aliases).
func CanonicalPath(path string) (string, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err == nil {
		return resolved, nil
	}
	if !os.IsNotExist(err) {
		return "", err
	}
	parent := filepath.Dir(path)
	if parent == path {
		return "", err
	}
	resolved, err = CanonicalPath(parent)
	if err != nil {
		return "", err
	}
	return filepath.Join(resolved, filepath.Base(path)), nil
}

// LoadState fails closed on malformed receipts. A missing receipt returns nil;
// lifecycle callers decide whether this is an old ready checkout or a new one.
func LoadState(dir, checkout string) (*State, error) {
	var err error
	checkout, err = CanonicalPath(checkout)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(statePath(dir, checkout))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var state State
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, fmt.Errorf("decode checkout hook state: %w", err)
	}
	if err := state.validate(); err != nil {
		return nil, err
	}
	if state.CheckoutPath != checkout {
		return nil, errors.New("checkout hook receipt path mismatch")
	}
	return &state, nil
}

func (s State) validate() error {
	if s.Version != 1 || !filepath.IsAbs(s.CheckoutPath) || s.Generation == "" || s.TaskID == "" {
		return errors.New("invalid checkout hook receipt identity")
	}
	switch s.Status {
	case "pending", "succeeded", "failed":
		return nil
	default:
		return errors.New("invalid checkout hook receipt status")
	}
}

// SaveState atomically replaces a private sidecar. dir must be daemon-owned and
// outside the repository tree. Error must already be bounded and redacted.
func SaveState(dir string, state State) error {
	var err error
	state.CheckoutPath, err = CanonicalPath(state.CheckoutPath)
	if err != nil {
		return err
	}
	if err := state.validate(); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	data, err := json.Marshal(state)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".receipt-*")
	if err != nil {
		return err
	}
	name := f.Name()
	defer os.Remove(name)
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(name, statePath(dir, state.CheckoutPath))
}
