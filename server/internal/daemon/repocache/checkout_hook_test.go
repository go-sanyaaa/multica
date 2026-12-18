package repocache

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSparseCheckoutMaterializesLifecycleHandler(t *testing.T) {
	source := createMonorepoFixture(t)
	path := filepath.Join(source, ".multica/hooks/after-checkout.sh")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("exit 0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := runGitOutput("-C", source, "add", "."); err != nil {
		t.Fatal(err)
	}
	if _, err := runGitOutput("-C", source, "-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "-m", "declare lifecycle handler"); err != nil {
		t.Fatal(err)
	}
	for _, isolated := range []bool{false, true} {
		cache := New(t.TempDir(), testLogger())
		if err := cache.Sync("ws", []RepoInfo{{URL: source}}); err != nil {
			t.Fatal(err)
		}
		pending := false
		result, err := cache.CreateWorktree(WorktreeParams{
			WorkspaceID: "ws", RepoURL: source, WorkDir: t.TempDir(), AgentName: "test", TaskID: "01950000-0000-7000-8000-000000000001",
			IsolatedGitMetadata: isolated, SparsePaths: []string{"services/api"},
			BeforeCreate: func(path string) error {
				if _, err := os.Stat(path); !os.IsNotExist(err) {
					t.Fatalf("pending receipt must precede creation: %v", err)
				}
				pending = true
				return nil
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		if !pending || !result.Created {
			t.Fatalf("pending=%v created=%v", pending, result.Created)
		}
		assertPathExists(t, result.Path, ".multica/hooks/after-checkout.sh", true)
		assertPathExists(t, result.Path, "apps/web/index.ts", false)
	}
}
