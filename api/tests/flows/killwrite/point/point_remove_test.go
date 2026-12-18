package point_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/point"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/snapshot"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/world"
)

func TestDeleteSpace_JudgesTheRestart(t *testing.T) {
	deleted := world.Scenario{Space: "s", Thread: "t"}
	testkit.Judge(t, point.DeleteSpace, []testkit.Judgement{
		{Name: "gone", Scenario: deleted, Applied: true},
		{
			Name: "kept whole", Scenario: deleted,
			Snap: snapshot.Snapshot{Spaces: []string{"s"}, Threads: []snapshot.Placement{{Thread: "t"}}},
		},
		{
			Name: "kept without its thread", Scenario: deleted, Intact: point.ErrHalfDeleted,
			Snap: snapshot.Snapshot{Spaces: []string{"s"}},
		},
	})
}

func TestDeleteRepo_JudgesTheRestart(t *testing.T) {
	deleted := world.Scenario{Repo: "r", Worktree: "w"}
	testkit.Judge(t, point.DeleteRepo, []testkit.Judgement{
		{Name: "gone with its worktree", Scenario: deleted, Applied: true},
		{
			Name: "worktree left", Scenario: deleted, Applied: true, Intact: point.ErrHalfDeleted,
			Snap: snapshot.Snapshot{Folders: []snapshot.Folder{{ID: "w"}}},
		},
	})
}

func TestDiscard_JudgesTheRestart(t *testing.T) {
	deleted := world.Scenario{Repo: "r", Worktree: "w"}
	testkit.Judge(t, point.Discard, []testkit.Judgement{
		{Name: "discarded", Scenario: deleted, Applied: true, Snap: snapshot.Snapshot{Folders: []snapshot.Folder{{ID: "r"}}}},
		{
			Name: "kept whole", Scenario: deleted,
			Snap: snapshot.Snapshot{Folders: []snapshot.Folder{{ID: "r"}, {ID: "w"}}},
		},
		{Name: "repo lost", Scenario: deleted, Applied: true, Intact: snapshot.ErrLost},
	})
}

func TestDeleteSpace_RunsAgainstADaemon(t *testing.T) {
	t.Parallel()
	require.ErrorIs(t, testkit.RunPoint(t, point.DeleteSpace, fakedaemon.FlagTorn), point.ErrHalfDeleted)
}
