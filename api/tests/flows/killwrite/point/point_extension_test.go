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

func TestInstall_JudgesTheRestart(t *testing.T) {
	testkit.Judge(t, point.Install, []testkit.Judgement{
		{Name: "at the package version", Applied: true, Snap: snapshot.Snapshot{Extensions: []snapshot.Extension{{ID: "x", Version: "1"}}}},
		{Name: "not yet visible"},
		{
			Name: "at a version nobody wrote", Intact: point.ErrWrongVersion,
			Snap: snapshot.Snapshot{Extensions: []snapshot.Extension{{ID: "x", Version: "9"}}},
		},
	})
}

func TestUpdateAndMigrate_JudgeTheRestart(t *testing.T) {
	scenario, folders, placed, recorded := testkit.Survivor()
	bare := func(
		version string,
	) (
		snap snapshot.Snapshot,
	) {
		snap = snapshot.Snapshot{Extensions: []snapshot.Extension{{ID: "x", Version: version}}}
		return snap
	}
	kept := func(
		version string,
	) (
		snap snapshot.Snapshot,
	) {
		snap = bare(version)
		snap.Folders, snap.Threads, snap.Records = folders, placed, recorded
		return snap
	}
	testkit.Judge(t, point.Update, []testkit.Judgement{
		{Name: "updated", Scenario: scenario, Applied: true, Snap: kept("2")},
		{Name: "still old", Scenario: scenario, Snap: kept("1")},
		{Name: "lost its thread", Scenario: scenario, Applied: true, Snap: bare("2"), Intact: snapshot.ErrLost},
		{Name: "unknown version", Scenario: scenario, Snap: kept("9"), Intact: point.ErrWrongVersion},
		{Name: "extension lost", Scenario: scenario, Snap: snapshot.Snapshot{Folders: folders, Threads: placed, Records: recorded}, Intact: snapshot.ErrLost},
	})
	testkit.Judge(t, point.Migrate, []testkit.Judgement{
		{Name: "migrated", Scenario: scenario, Applied: true, Snap: kept("3")},
		{Name: "still old", Scenario: scenario, Snap: kept("1")},
		{Name: "lost its thread", Scenario: scenario, Applied: true, Snap: bare("3"), Intact: snapshot.ErrLost},
	})
}

func TestDisableAndUninstall_JudgeTheRestart(t *testing.T) {
	scenario, folders, placed, recorded := testkit.Survivor()
	detached := []snapshot.Folder{{ID: "f", Owner: "x", Detached: true}}
	busy := []snapshot.Folder{{ID: "f", Owner: "x"}}
	busy[0].State.Kind = "busy"
	held := func(desired string) snapshot.Snapshot {
		return snapshot.Snapshot{
			Extensions: []snapshot.Extension{{ID: "x", Desired: desired}},
			Folders:    folders, Threads: placed, Records: recorded,
		}
	}
	testkit.Judge(t, point.Disable, []testkit.Judgement{
		{Name: "disabled", Scenario: scenario, Applied: true, Snap: held("disabled")},
		{Name: "still on", Scenario: scenario, Snap: held("enabled")},
		{
			Name: "folder left busy", Scenario: scenario, Applied: true, Intact: snapshot.ErrBusy,
			Snap: snapshot.Snapshot{
				Extensions: []snapshot.Extension{{ID: "x", Desired: "disabled"}},
				Folders:    busy, Threads: placed, Records: recorded,
			},
		},
	})
	testkit.Judge(t, point.Uninstall, []testkit.Judgement{
		{Name: "uninstalled, thread kept", Scenario: scenario, Applied: true, Snap: snapshot.Snapshot{Folders: detached, Threads: placed, Records: recorded}},
		{Name: "kept", Scenario: scenario, Snap: held("enabled")},
		{
			Name: "thread orphaned", Scenario: scenario, Applied: true, Intact: snapshot.ErrOrphan,
			Snap: snapshot.Snapshot{Threads: placed, Records: recorded},
		},
		{
			Name: "folder brought back", Scenario: scenario, Applied: true, Intact: point.ErrBroughtBack,
			Snap: snapshot.Snapshot{Folders: folders, Threads: placed, Records: recorded},
		},
	})
}

func TestExtensionPoints_RefuseASeedWithoutAnOwnedFolder(t *testing.T) {
	t.Parallel()
	require.ErrorIs(t, testkit.RunPoint(t, point.Update, fakedaemon.FlagNoFolder), world.ErrNoOwnedFolder)
}
