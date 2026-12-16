package killwrite_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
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
	config := killwrite.Config{
		Subject: extkit.RerunSubject{ID: "x", Version: "1"},
		Update:  extkit.RerunSubject{ID: "x", Version: "2"},
		Migrate: extkit.RerunSubject{ID: "x", Version: "3"},
	}
	byName := map[string]killwrite.Point{}
	for _, point := range killwrite.Points(config) {
		byName[point.Name] = point
	}
	moved := killwrite.Scenario{Thread: "t", Source: "a", Target: "b"}
	deleted := killwrite.Scenario{Space: "s", Thread: "t", Repo: "r", Worktree: "w"}
	counted := killwrite.Scenario{Thread: "t", Threads: 1, Worktrees: 1}
	worktree := killwrite.Folder{Owner: "git"}
	tests := []struct {
		name     string
		point    string
		scenario killwrite.Scenario
		snap     killwrite.Snapshot
		applied  bool
		intact   error
	}{
		{
			name: "moved thread", point: killwrite.PointThreadMove, scenario: moved, applied: true,
			snap: killwrite.Snapshot{Threads: []killwrite.Placement{{Thread: "t", Folder: "b"}}},
		},
		{
			name: "thread left in its source", point: killwrite.PointThreadMove, scenario: moved,
			snap: killwrite.Snapshot{Threads: []killwrite.Placement{{Thread: "t", Folder: "a"}}},
		},
		{
			name: "thread in a third folder", point: killwrite.PointThreadMove, scenario: moved,
			snap: killwrite.Snapshot{Threads: []killwrite.Placement{{Thread: "t", Folder: "c"}}}, intact: killwrite.ErrHalfMoved,
		},
		{
			name: "thread lost in the move", point: killwrite.PointThreadMove, scenario: moved,
			snap: killwrite.Snapshot{}, intact: killwrite.ErrNoThread,
		},
		{
			name: "space gone", point: killwrite.PointDeleteSpace, scenario: deleted, applied: true,
			snap: killwrite.Snapshot{},
		},
		{
			name: "space kept whole", point: killwrite.PointDeleteSpace, scenario: deleted,
			snap: killwrite.Snapshot{Spaces: []string{"s"}, Threads: []killwrite.Placement{{Thread: "t"}}},
		},
		{
			name: "space kept without its thread", point: killwrite.PointDeleteSpace, scenario: deleted,
			snap: killwrite.Snapshot{Spaces: []string{"s"}}, intact: killwrite.ErrHalfDeleted,
		},
		{
			name: "repo gone with its worktree", point: killwrite.PointDeleteRepo, scenario: deleted, applied: true,
			snap: killwrite.Snapshot{},
		},
		{
			name: "repo gone, worktree left", point: killwrite.PointDeleteRepo, scenario: deleted, applied: true,
			snap: killwrite.Snapshot{Folders: []killwrite.Folder{{ID: "w"}}}, intact: killwrite.ErrHalfDeleted,
		},
		{
			name: "worktree discarded", point: killwrite.PointDiscard, scenario: deleted, applied: true,
			snap: killwrite.Snapshot{Folders: []killwrite.Folder{{ID: "r"}}},
		},
		{
			name: "pending thread deleted", point: killwrite.PointDeletePending, scenario: deleted, applied: true,
			snap: killwrite.Snapshot{},
		},
		{
			name: "pending thread kept", point: killwrite.PointDeletePending, scenario: deleted,
			snap: killwrite.Snapshot{Threads: []killwrite.Placement{{Thread: "t"}}},
		},
		{
			name: "thread created", point: killwrite.PointNewThread, scenario: deleted,
			snap: killwrite.Snapshot{Threads: []killwrite.Placement{{Thread: "t"}}}, applied: true,
		},
		{
			name: "thread not created", point: killwrite.PointNewThread, scenario: deleted,
			snap: killwrite.Snapshot{},
		},
		{
			name: "owned thread not created", point: killwrite.PointNewOwnedThread, scenario: counted,
			snap: killwrite.Snapshot{Threads: []killwrite.Placement{{Thread: "a"}}},
		},
		{
			name: "owned thread created once", point: killwrite.PointNewOwnedThread, scenario: counted, applied: true,
			snap: killwrite.Snapshot{Threads: []killwrite.Placement{{Thread: "a"}, {Thread: "b"}}},
		},
		{
			name: "owned thread created twice", point: killwrite.PointNewOwnedThread, scenario: counted, applied: true,
			snap:   killwrite.Snapshot{Threads: []killwrite.Placement{{Thread: "a"}, {Thread: "b"}, {Thread: "c"}}},
			intact: killwrite.ErrDuplicate,
		},
		{
			name: "branch-out not applied", point: killwrite.PointBranchOut, scenario: counted,
			snap: killwrite.Snapshot{Folders: []killwrite.Folder{worktree}, Threads: []killwrite.Placement{{Thread: "t"}}},
		},
		{
			name: "branch-out made one worktree", point: killwrite.PointBranchOut, scenario: counted, applied: true,
			snap: killwrite.Snapshot{
				Folders: []killwrite.Folder{worktree, worktree},
				Threads: []killwrite.Placement{{Thread: "t"}},
			},
		},
		{
			name: "branch-out made two worktrees", point: killwrite.PointBranchOut, scenario: counted, applied: true,
			snap: killwrite.Snapshot{
				Folders: []killwrite.Folder{worktree, worktree, worktree},
				Threads: []killwrite.Placement{{Thread: "t"}},
			},
			intact: killwrite.ErrDuplicate,
		},
		{
			name: "branch-out lost its thread", point: killwrite.PointBranchOut, scenario: counted, applied: true,
			snap:   killwrite.Snapshot{Folders: []killwrite.Folder{worktree, worktree}},
			intact: killwrite.ErrNoThread,
		},
		{
			name: "install at the package version", point: killwrite.PointInstall, applied: true,
			snap: killwrite.Snapshot{Extensions: []killwrite.Extension{{ID: "x", Version: "1"}}},
		},
		{
			name: "install not yet visible", point: killwrite.PointInstall,
			snap: killwrite.Snapshot{},
		},
		{
			name: "update at the new version", point: killwrite.PointUpdate, applied: true,
			snap: killwrite.Snapshot{Extensions: []killwrite.Extension{{ID: "x", Version: "2"}}},
		},
		{
			name: "update still at the old version", point: killwrite.PointUpdate,
			snap: killwrite.Snapshot{Extensions: []killwrite.Extension{{ID: "x", Version: "1"}}},
		},
		{
			name: "migrate at the migrated version", point: killwrite.PointMigrate, applied: true,
			snap: killwrite.Snapshot{Extensions: []killwrite.Extension{{ID: "x", Version: "3"}}},
		},
		{
			name: "disabled extension", point: killwrite.PointDisable, applied: true,
			snap: killwrite.Snapshot{Extensions: []killwrite.Extension{{ID: "x", Desired: "disabled"}}},
		},
		{
			name: "extension still on", point: killwrite.PointDisable,
			snap: killwrite.Snapshot{Extensions: []killwrite.Extension{{ID: "x", Desired: "enabled"}}},
		},
		{
			name: "extension uninstalled", point: killwrite.PointUninstall, applied: true,
			snap: killwrite.Snapshot{},
		},
		{
			name: "extension kept", point: killwrite.PointUninstall,
			snap: killwrite.Snapshot{Extensions: []killwrite.Extension{{ID: "x"}}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			point := byName[tc.point]
			require.Equal(t, tc.applied, point.Applied(tc.scenario, tc.snap))
			err := point.Intact(tc.scenario, tc.snap)
			if tc.intact == nil {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, tc.intact)
		})
	}
}
