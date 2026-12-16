package killwrite_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite"
)

var documented = []string{
	killwrite.PointNewThread,
	killwrite.PointNewOwnedThread,
	killwrite.PointDeletePending,
	killwrite.PointBranchOut,
	killwrite.PointThreadMove,
	killwrite.PointDeleteSpace,
	killwrite.PointDeleteRepo,
	killwrite.PointDiscard,
	killwrite.PointMigrate,
	killwrite.PointInstall,
	killwrite.PointUpdate,
	killwrite.PointDisable,
	killwrite.PointUninstall,
}

func TestPoints_NameEveryDurableWriteOfTheList(t *testing.T) {
	var names []string
	for _, point := range killwrite.Points(killwrite.Config{}) {
		names = append(names, point.Name)
	}
	require.ElementsMatch(t, documented, names)
}

func TestPoints_JudgeWhatTheRestartLeft(t *testing.T) {
	byName := map[string]killwrite.Point{}
	for _, point := range killwrite.Points(killwrite.Config{}) {
		byName[point.Name] = point
	}
	moved := &killwrite.World{Thread: "t", Source: "a", Target: "b"}
	deleted := &killwrite.World{Space: "s", Thread: "t", Repo: "r", Worktree: "w"}
	tests := []struct {
		name    string
		point   string
		world   *killwrite.World
		snap    killwrite.Snapshot
		applied bool
		intact  error
	}{
		{
			name: "moved thread", point: killwrite.PointThreadMove, world: moved, applied: true,
			snap: killwrite.Snapshot{Threads: []killwrite.Placement{{Thread: "t", Folder: "b"}}},
		},
		{
			name: "thread left in its source", point: killwrite.PointThreadMove, world: moved,
			snap: killwrite.Snapshot{Threads: []killwrite.Placement{{Thread: "t", Folder: "a"}}},
		},
		{
			name: "thread in a third folder", point: killwrite.PointThreadMove, world: moved,
			snap: killwrite.Snapshot{Threads: []killwrite.Placement{{Thread: "t", Folder: "c"}}}, intact: killwrite.ErrHalfMoved,
		},
		{
			name: "thread lost in the move", point: killwrite.PointThreadMove, world: moved,
			snap: killwrite.Snapshot{}, intact: killwrite.ErrNoThread,
		},
		{
			name: "space gone", point: killwrite.PointDeleteSpace, world: deleted, applied: true,
			snap: killwrite.Snapshot{},
		},
		{
			name: "space kept whole", point: killwrite.PointDeleteSpace, world: deleted,
			snap: killwrite.Snapshot{Spaces: []string{"s"}, Threads: []killwrite.Placement{{Thread: "t"}}},
		},
		{
			name: "space kept without its thread", point: killwrite.PointDeleteSpace, world: deleted,
			snap: killwrite.Snapshot{Spaces: []string{"s"}}, intact: killwrite.ErrHalfDeleted,
		},
		{
			name: "repo gone with its worktree", point: killwrite.PointDeleteRepo, world: deleted, applied: true,
			snap: killwrite.Snapshot{},
		},
		{
			name: "repo gone, worktree left", point: killwrite.PointDeleteRepo, world: deleted, applied: true,
			snap: killwrite.Snapshot{Folders: []killwrite.Folder{{ID: "w"}}}, intact: killwrite.ErrHalfDeleted,
		},
		{
			name: "worktree discarded", point: killwrite.PointDiscard, world: deleted, applied: true,
			snap: killwrite.Snapshot{Folders: []killwrite.Folder{{ID: "r"}}},
		},
		{
			name: "pending thread deleted", point: killwrite.PointDeletePending, world: deleted, applied: true,
			snap: killwrite.Snapshot{},
		},
		{
			name: "thread created", point: killwrite.PointNewThread, world: deleted,
			snap: killwrite.Snapshot{Threads: []killwrite.Placement{{Thread: "t"}}}, applied: true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			point := byName[tc.point]
			require.Equal(t, tc.applied, point.Applied(tc.world, tc.snap))
			err := point.Intact(tc.world, tc.snap)
			if tc.intact == nil {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, tc.intact)
		})
	}
}
