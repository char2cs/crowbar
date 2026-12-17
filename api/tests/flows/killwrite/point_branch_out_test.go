package killwrite_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite"
)

func TestBranchOut_JudgesTheRestart(t *testing.T) {
	counted := killwrite.Scenario{Thread: "t", Worktrees: 1}
	worktree := killwrite.Folder{Owner: "git"}
	thread := []killwrite.Placement{{Thread: "t"}}
	judge(t, killwrite.PointBranchOut, []judgement{
		{name: "not applied", scenario: counted, snap: killwrite.Snapshot{Folders: []killwrite.Folder{worktree}, Threads: thread}},
		{
			name: "one worktree", scenario: counted, applied: true,
			snap: killwrite.Snapshot{Folders: []killwrite.Folder{worktree, worktree}, Threads: thread},
		},
		{
			name: "two worktrees", scenario: counted, applied: true, intact: killwrite.ErrDuplicate,
			snap: killwrite.Snapshot{Folders: []killwrite.Folder{worktree, worktree, worktree}, Threads: thread},
		},
		{
			name: "thread lost", scenario: counted, applied: true, intact: killwrite.ErrNoThread,
			snap: killwrite.Snapshot{Folders: []killwrite.Folder{worktree, worktree}},
		},
	})
}
