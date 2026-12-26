package point_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/testkit/judging"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/point"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/snapshot"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/world"
)

func TestBranchOut_JudgesTheRestart(t *testing.T) {
	counted := world.Scenario{Thread: "t", Repo: "r", Worktrees: 1}
	worktree := snapshot.Folder{Owner: "git"}
	thread := []snapshot.Placement{{Thread: "t", Folder: "w"}}
	waiting := []snapshot.Placement{{Thread: "t", Folder: "r"}}
	judging.Judge(t, point.BranchOut, []judging.Judgement{
		{Name: "not applied", Scenario: counted, Snap: snapshot.Snapshot{Folders: []snapshot.Folder{worktree}, Threads: thread}},
		{
			Name: "one worktree, the turn still writing", Scenario: counted,
			Snap: snapshot.Snapshot{Folders: []snapshot.Folder{worktree, worktree}, Threads: thread, Records: []snapshot.Record{{ID: "t", Working: true}}},
		},
		{
			Name: "one worktree, the thread not yet moved into it", Scenario: counted,
			Snap: snapshot.Snapshot{Folders: []snapshot.Folder{worktree, worktree}, Threads: waiting},
		},
		{
			Name: "one worktree", Scenario: counted, Applied: true,
			Snap: snapshot.Snapshot{Folders: []snapshot.Folder{worktree, worktree}, Threads: thread},
		},
		{
			Name: "two worktrees", Scenario: counted, Applied: true, Intact: snapshot.ErrDuplicate,
			Snap: snapshot.Snapshot{Folders: []snapshot.Folder{worktree, worktree, worktree}, Threads: thread},
		},
		{
			Name: "thread lost", Scenario: counted, Applied: true, Intact: world.ErrNoThread,
			Snap: snapshot.Snapshot{Folders: []snapshot.Folder{worktree, worktree}},
		},
	})
}
