package killwrite_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/behaviour"
)

func survivor() (
	killwrite.Scenario,
	[]killwrite.Folder,
	[]killwrite.Placement,
	[]killwrite.Record,
) {
	return killwrite.Scenario{Thread: "t"},
		[]killwrite.Folder{{ID: "f", Owner: "x"}},
		[]killwrite.Placement{{Thread: "t", Folder: "f"}},
		[]killwrite.Record{{ID: "t"}}
}

func TestInstall_JudgesTheRestart(t *testing.T) {
	judge(t, killwrite.PointInstall, []judgement{
		{name: "at the package version", applied: true, snap: killwrite.Snapshot{Extensions: []killwrite.Extension{{ID: "x", Version: "1"}}}},
		{name: "not yet visible"},
		{
			name: "at a version nobody wrote", intact: killwrite.ErrWrongVersion,
			snap: killwrite.Snapshot{Extensions: []killwrite.Extension{{ID: "x", Version: "9"}}},
		},
	})
}

func TestUpdateAndMigrate_JudgeTheRestart(t *testing.T) {
	scenario, folders, placed, recorded := survivor()
	bare := func(
		version string,
	) (
		snap killwrite.Snapshot,
	) {
		snap = killwrite.Snapshot{Extensions: []killwrite.Extension{{ID: "x", Version: version}}}
		return snap
	}
	kept := func(
		version string,
	) (
		snap killwrite.Snapshot,
	) {
		snap = bare(version)
		snap.Folders, snap.Threads, snap.Records = folders, placed, recorded
		return snap
	}
	judge(t, killwrite.PointUpdate, []judgement{
		{name: "updated", scenario: scenario, applied: true, snap: kept("2")},
		{name: "still old", scenario: scenario, snap: kept("1")},
		{name: "lost its thread", scenario: scenario, applied: true, snap: bare("2"), intact: killwrite.ErrLost},
		{name: "unknown version", scenario: scenario, snap: kept("9"), intact: killwrite.ErrWrongVersion},
		{name: "extension lost", scenario: scenario, snap: killwrite.Snapshot{Folders: folders, Threads: placed, Records: recorded}, intact: killwrite.ErrLost},
	})
	judge(t, killwrite.PointMigrate, []judgement{
		{name: "migrated", scenario: scenario, applied: true, snap: kept("3")},
		{name: "still old", scenario: scenario, snap: kept("1")},
		{name: "lost its thread", scenario: scenario, applied: true, snap: bare("3"), intact: killwrite.ErrLost},
	})
}

func TestDisableAndUninstall_JudgeTheRestart(t *testing.T) {
	scenario, folders, placed, recorded := survivor()
	detached := []killwrite.Folder{{ID: "f", Owner: "x", Detached: true}}
	busy := []killwrite.Folder{{ID: "f", Owner: "x"}}
	busy[0].State.Kind = "busy"
	held := func(desired string) killwrite.Snapshot {
		return killwrite.Snapshot{
			Extensions: []killwrite.Extension{{ID: "x", Desired: desired}},
			Folders:    folders, Threads: placed, Records: recorded,
		}
	}
	judge(t, killwrite.PointDisable, []judgement{
		{name: "disabled", scenario: scenario, applied: true, snap: held("disabled")},
		{name: "still on", scenario: scenario, snap: held("enabled")},
		{
			name: "folder left busy", scenario: scenario, applied: true, intact: killwrite.ErrBusy,
			snap: killwrite.Snapshot{
				Extensions: []killwrite.Extension{{ID: "x", Desired: "disabled"}},
				Folders:    busy, Threads: placed, Records: recorded,
			},
		},
	})
	judge(t, killwrite.PointUninstall, []judgement{
		{name: "uninstalled, thread kept", scenario: scenario, applied: true, snap: killwrite.Snapshot{Folders: detached, Threads: placed, Records: recorded}},
		{name: "kept", scenario: scenario, snap: held("enabled")},
		{
			name: "thread orphaned", scenario: scenario, applied: true, intact: killwrite.ErrOrphan,
			snap: killwrite.Snapshot{Threads: placed, Records: recorded},
		},
		{
			name: "folder brought back", scenario: scenario, applied: true, intact: killwrite.ErrBroughtBack,
			snap: killwrite.Snapshot{Folders: folders, Threads: placed, Records: recorded},
		},
	})
}

func TestExtensionPoints_RefuseASeedWithoutAnOwnedFolder(t *testing.T) {
	t.Parallel()
	require.ErrorIs(t, runPoint(t, killwrite.PointUpdate, behaviour.FlagNoFolder), killwrite.ErrNoOwnedFolder)
}
