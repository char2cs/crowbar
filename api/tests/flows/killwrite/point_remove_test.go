package killwrite_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/behaviour"
)

func TestDeleteSpace_JudgesTheRestart(t *testing.T) {
	deleted := killwrite.Scenario{Space: "s", Thread: "t"}
	judge(t, killwrite.PointDeleteSpace, []judgement{
		{name: "gone", scenario: deleted, applied: true},
		{
			name: "kept whole", scenario: deleted,
			snap: killwrite.Snapshot{Spaces: []string{"s"}, Threads: []killwrite.Placement{{Thread: "t"}}},
		},
		{
			name: "kept without its thread", scenario: deleted, intact: killwrite.ErrHalfDeleted,
			snap: killwrite.Snapshot{Spaces: []string{"s"}},
		},
	})
}

func TestDeleteRepo_JudgesTheRestart(t *testing.T) {
	deleted := killwrite.Scenario{Repo: "r", Worktree: "w"}
	judge(t, killwrite.PointDeleteRepo, []judgement{
		{name: "gone with its worktree", scenario: deleted, applied: true},
		{
			name: "worktree left", scenario: deleted, applied: true, intact: killwrite.ErrHalfDeleted,
			snap: killwrite.Snapshot{Folders: []killwrite.Folder{{ID: "w"}}},
		},
	})
}

func TestDiscard_JudgesTheRestart(t *testing.T) {
	deleted := killwrite.Scenario{Repo: "r", Worktree: "w"}
	judge(t, killwrite.PointDiscard, []judgement{
		{name: "discarded", scenario: deleted, applied: true, snap: killwrite.Snapshot{Folders: []killwrite.Folder{{ID: "r"}}}},
		{
			name: "kept whole", scenario: deleted,
			snap: killwrite.Snapshot{Folders: []killwrite.Folder{{ID: "r"}, {ID: "w"}}},
		},
		{name: "repo lost", scenario: deleted, applied: true, intact: killwrite.ErrLost},
	})
}

func TestDeleteSpace_RunsAgainstADaemon(t *testing.T) {
	t.Parallel()
	require.ErrorIs(t, runPoint(t, killwrite.PointDeleteSpace, behaviour.FlagTorn), killwrite.ErrHalfDeleted)
}
