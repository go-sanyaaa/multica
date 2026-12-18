package service

import (
	"testing"

	"github.com/multica-ai/multica/server/internal/events"
	"github.com/multica-ai/multica/server/internal/testutil"
	"github.com/multica-ai/multica/server/internal/util"
	db "github.com/multica-ai/multica/server/pkg/db/generated"
	"github.com/multica-ai/multica/server/pkg/protocol"
	"github.com/multica-ai/multica/server/pkg/taskfailure"
)

func TestCheckoutHookFailureBlocksIssueWithoutRetry(t *testing.T) {
	pool := newResolveOriginatorPool(t)
	ws, user, agentID, _ := seedAttributionFixture(t, pool)
	fx := testutil.New(pool, ws, user)
	svc := NewTaskService(db.New(pool), pool, nil, events.New())
	var runtimeID string
	fx.QueryRow(t, `SELECT runtime_id FROM agent WHERE id = $1`, agentID).Scan(&runtimeID)
	for _, status := range []string{"in_progress", "done", "cancelled"} {
		t.Run(status, func(t *testing.T) {
			issue := fx.Issue(t, "checkout hook", testutil.Cols{"status": status})
			id := fx.Task(t, agentID, testutil.Cols{"runtime_id": runtimeID, "issue_id": issue, "status": "running", "max_attempts": 3})
			_, changed, err := svc.FailTaskWithTransition(t.Context(), util.MustParseUUID(id), protocol.TaskFailRequest{Error: "checkout hook exited 17", FailureReason: taskfailure.ReasonCheckoutHookFailed.String()})
			if err != nil || !changed {
				t.Fatalf("changed=%v err=%v", changed, err)
			}
			var got string
			fx.QueryRow(t, `SELECT status FROM issue WHERE id = $1`, issue).Scan(&got)
			want := status
			if status == "in_progress" {
				want = "blocked"
			}
			if got != want {
				t.Fatalf("status=%s want %s", got, want)
			}
			if n := fx.Count(t, `SELECT count(*) FROM agent_task_queue WHERE parent_task_id = $1`, id); n != 0 {
				t.Fatalf("retry children=%d", n)
			}
		})
	}
	t.Run("another active run retains ownership", func(t *testing.T) {
		issue := fx.Issue(t, "active checkout", testutil.Cols{"status": "in_progress"})
		id := fx.Task(t, agentID, testutil.Cols{"runtime_id": runtimeID, "issue_id": issue, "status": "running"})
		fx.Task(t, agentID, testutil.Cols{"runtime_id": runtimeID, "issue_id": issue, "status": "running"})
		_, _, err := svc.FailTaskWithTransition(t.Context(), util.MustParseUUID(id), protocol.TaskFailRequest{Error: "hook failed", FailureReason: taskfailure.ReasonCheckoutHookFailed.String()})
		if err != nil {
			t.Fatal(err)
		}
		var status string
		fx.QueryRow(t, `SELECT status FROM issue WHERE id = $1`, issue).Scan(&status)
		if status != "in_progress" {
			t.Fatalf("other run lost ownership: %s", status)
		}
	})
}
