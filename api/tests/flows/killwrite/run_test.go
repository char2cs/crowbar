package killwrite_test

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/tests/extkit"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/point"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/session"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/snapshot"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/world"
	"github.com/stretchr/testify/require"
)

const fakeServeFailed = 6

func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == "serve" {
		if err := fakedaemon.Serve(os.Getenv(script.EnvScript)); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(fakeServeFailed)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestKillWrite_SurvivesAKillAtEveryCommit(t *testing.T) {
	if os.Getenv(world.EnvGate) == "" {
		t.Skipf("%s is set by the merge gate, which builds crowbar with testhooks", world.EnvGate)
	}
	config, err := world.ConfigFromEnv(os.Getenv)
	require.NoError(t, err)
	for _, point := range point.Points(config) {
		t.Run(point.Name, func(t *testing.T) {
			t.Parallel()
			require.NoError(t, killwrite.Run(t.Context(), config, socketDir(t), point))
		})
	}
	t.Run(killwrite.PointBootMigration, func(t *testing.T) {
		t.Parallel()
		require.NoError(t, killwrite.RunBootMigration(t.Context(), config, socketDir(t)))
	})
}

func TestRun_KillsEveryCommitOfEveryPoint(t *testing.T) {
	for _, point := range point.Points(fakeConfig(t)) {
		t.Run(point.Name, func(t *testing.T) {
			t.Parallel()
			require.NoError(t, runPoint(t, point.Name))
		})
	}
}

func TestRun_FlagsAHookThatMissedACommit(t *testing.T) {
	t.Parallel()
	require.ErrorIs(t, runPoint(t, point.PointDeleteSpace, fakedaemon.FlagTwice, fakedaemon.FlagSkipFirst), killwrite.ErrMissedKill)
}

func fakeConfig(
	t *testing.T,
	flags ...string,
) world.Config {
	t.Helper()
	exe, err := os.Executable()
	require.NoError(t, err)
	return world.Config{
		Binary:          daemon.Binary{Path: exe},
		BranchOutScript: strings.Join(append([]string{fakedaemon.ScriptName}, flags...), fakedaemon.ScriptSplit),
		Subject:         extkit.RerunSubject{ID: "ext", Version: "1", Package: "ext@1"},
		Update:          extkit.RerunSubject{ID: "ext", Version: "2", Package: "ext@2"},
		Migrate:         extkit.RerunSubject{ID: "ext", Version: "3", Package: "ext@3"},
	}
}

func socketDir(
	t *testing.T,
) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "kw")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, os.RemoveAll(dir)) })
	return dir
}

func runPoint(
	t *testing.T,
	name string,
	flags ...string,
) error {
	t.Helper()
	config := fakeConfig(t, flags...)
	for _, point := range point.Points(config) {
		if point.Name == name {
			return killwrite.Run(t.Context(), config, t.TempDir(), point)
		}
	}
	require.Failf(t, "no such point", "%q", name)
	return nil
}

func survivor() (
	world.Scenario,
	[]snapshot.Folder,
	[]snapshot.Placement,
	[]snapshot.Record,
) {
	return world.Scenario{Thread: "t"},
		[]snapshot.Folder{{ID: "f", Owner: "x"}},
		[]snapshot.Placement{{Thread: "t", Folder: "f"}},
		[]snapshot.Record{{ID: "t"}}
}

func TestInstall_JudgesTheRestart(t *testing.T) {
	judge(t, point.PointInstall, []judgement{
		{name: "at the package version", applied: true, snap: snapshot.Snapshot{Extensions: []snapshot.Extension{{ID: "x", Version: "1"}}}},
		{name: "not yet visible"},
		{
			name: "at a version nobody wrote", intact: point.ErrWrongVersion,
			snap: snapshot.Snapshot{Extensions: []snapshot.Extension{{ID: "x", Version: "9"}}},
		},
	})
}

func TestUpdateAndMigrate_JudgeTheRestart(t *testing.T) {
	scenario, folders, placed, recorded := survivor()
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
	judge(t, point.PointUpdate, []judgement{
		{name: "updated", scenario: scenario, applied: true, snap: kept("2")},
		{name: "still old", scenario: scenario, snap: kept("1")},
		{name: "lost its thread", scenario: scenario, applied: true, snap: bare("2"), intact: snapshot.ErrLost},
		{name: "unknown version", scenario: scenario, snap: kept("9"), intact: point.ErrWrongVersion},
		{name: "extension lost", scenario: scenario, snap: snapshot.Snapshot{Folders: folders, Threads: placed, Records: recorded}, intact: snapshot.ErrLost},
	})
	judge(t, point.PointMigrate, []judgement{
		{name: "migrated", scenario: scenario, applied: true, snap: kept("3")},
		{name: "still old", scenario: scenario, snap: kept("1")},
		{name: "lost its thread", scenario: scenario, applied: true, snap: bare("3"), intact: snapshot.ErrLost},
	})
}

func TestDisableAndUninstall_JudgeTheRestart(t *testing.T) {
	scenario, folders, placed, recorded := survivor()
	detached := []snapshot.Folder{{ID: "f", Owner: "x", Detached: true}}
	busy := []snapshot.Folder{{ID: "f", Owner: "x"}}
	busy[0].State.Kind = "busy"
	held := func(desired string) snapshot.Snapshot {
		return snapshot.Snapshot{
			Extensions: []snapshot.Extension{{ID: "x", Desired: desired}},
			Folders:    folders, Threads: placed, Records: recorded,
		}
	}
	judge(t, point.PointDisable, []judgement{
		{name: "disabled", scenario: scenario, applied: true, snap: held("disabled")},
		{name: "still on", scenario: scenario, snap: held("enabled")},
		{
			name: "folder left busy", scenario: scenario, applied: true, intact: snapshot.ErrBusy,
			snap: snapshot.Snapshot{
				Extensions: []snapshot.Extension{{ID: "x", Desired: "disabled"}},
				Folders:    busy, Threads: placed, Records: recorded,
			},
		},
	})
	judge(t, point.PointUninstall, []judgement{
		{name: "uninstalled, thread kept", scenario: scenario, applied: true, snap: snapshot.Snapshot{Folders: detached, Threads: placed, Records: recorded}},
		{name: "kept", scenario: scenario, snap: held("enabled")},
		{
			name: "thread orphaned", scenario: scenario, applied: true, intact: snapshot.ErrOrphan,
			snap: snapshot.Snapshot{Threads: placed, Records: recorded},
		},
		{
			name: "folder brought back", scenario: scenario, applied: true, intact: point.ErrBroughtBack,
			snap: snapshot.Snapshot{Folders: folders, Threads: placed, Records: recorded},
		},
	})
}

func TestExtensionPoints_RefuseASeedWithoutAnOwnedFolder(t *testing.T) {
	t.Parallel()
	require.ErrorIs(t, runPoint(t, point.PointUpdate, fakedaemon.FlagNoFolder), world.ErrNoOwnedFolder)
}

func TestSession_ReapsAKillByTheHook(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		flags []string
	}{
		{name: "exit 137"},
		{name: "sigkill", flags: []string{fakedaemon.FlagSigKill}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.NoError(t, runPoint(t, point.PointNewThread, tc.flags...))
		})
	}
}

func TestSession_RefusesADeathTheHookDidNotCause(t *testing.T) {
	t.Parallel()
	err := runPoint(t, point.PointNewThread, fakedaemon.FlagCrash)
	var exit *exec.ExitError
	require.ErrorAs(t, err, &exit)
	require.Equal(t, fakedaemon.CrashStatus, exit.ExitCode())
}

func TestSnapshot_ReportsAnUnreadableTree(t *testing.T) {
	t.Parallel()
	require.ErrorIs(t, runPoint(t, point.PointNewThread, fakedaemon.FlagBadTree), session.ErrStatus)
}

func TestAct_ReportsARefusedAction(t *testing.T) {
	t.Parallel()
	require.ErrorIs(t, runPoint(t, point.PointNewOwnedThread, fakedaemon.FlagRefuse), session.ErrStatus)
}

func TestWorld_RefusesASeedItCannotBuild(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		point string
		flag  string
		want  error
	}{
		{name: "space without a repository", point: point.PointDeleteRepo, flag: fakedaemon.FlagNoRepo, want: world.ErrNoRepo},
		{name: "branch without a thread", point: point.PointBranchOut, flag: fakedaemon.FlagNoThread, want: world.ErrNoThread},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.ErrorIs(t, runPoint(t, tc.point, tc.flag), tc.want)
		})
	}
}

func TestDeleteSpace_JudgesTheRestart(t *testing.T) {
	deleted := world.Scenario{Space: "s", Thread: "t"}
	judge(t, point.PointDeleteSpace, []judgement{
		{name: "gone", scenario: deleted, applied: true},
		{
			name: "kept whole", scenario: deleted,
			snap: snapshot.Snapshot{Spaces: []string{"s"}, Threads: []snapshot.Placement{{Thread: "t"}}},
		},
		{
			name: "kept without its thread", scenario: deleted, intact: point.ErrHalfDeleted,
			snap: snapshot.Snapshot{Spaces: []string{"s"}},
		},
	})
}

func TestDeleteRepo_JudgesTheRestart(t *testing.T) {
	deleted := world.Scenario{Repo: "r", Worktree: "w"}
	judge(t, point.PointDeleteRepo, []judgement{
		{name: "gone with its worktree", scenario: deleted, applied: true},
		{
			name: "worktree left", scenario: deleted, applied: true, intact: point.ErrHalfDeleted,
			snap: snapshot.Snapshot{Folders: []snapshot.Folder{{ID: "w"}}},
		},
	})
}

func TestDiscard_JudgesTheRestart(t *testing.T) {
	deleted := world.Scenario{Repo: "r", Worktree: "w"}
	judge(t, point.PointDiscard, []judgement{
		{name: "discarded", scenario: deleted, applied: true, snap: snapshot.Snapshot{Folders: []snapshot.Folder{{ID: "r"}}}},
		{
			name: "kept whole", scenario: deleted,
			snap: snapshot.Snapshot{Folders: []snapshot.Folder{{ID: "r"}, {ID: "w"}}},
		},
		{name: "repo lost", scenario: deleted, applied: true, intact: snapshot.ErrLost},
	})
}

func TestDeleteSpace_RunsAgainstADaemon(t *testing.T) {
	t.Parallel()
	require.ErrorIs(t, runPoint(t, point.PointDeleteSpace, fakedaemon.FlagTorn), point.ErrHalfDeleted)
}

func TestThreadMove_JudgesTheRestart(t *testing.T) {
	moved := world.Scenario{Thread: "t", Source: "a", Target: "b"}
	judge(t, point.PointThreadMove, []judgement{
		{name: "moved", scenario: moved, applied: true, snap: snapshot.Snapshot{Threads: []snapshot.Placement{{Thread: "t", Folder: "b"}}}},
		{name: "left in its source", scenario: moved, snap: snapshot.Snapshot{Threads: []snapshot.Placement{{Thread: "t", Folder: "a"}}}},
		{
			name: "in a third folder", scenario: moved, intact: point.ErrHalfMoved,
			snap: snapshot.Snapshot{Threads: []snapshot.Placement{{Thread: "t", Folder: "c"}}},
		},
		{name: "lost", scenario: moved, applied: false, intact: world.ErrNoThread},
	})
}

func TestDeletePending_JudgesTheRestart(t *testing.T) {
	pending := world.Scenario{Thread: "t"}
	placed := []snapshot.Placement{{Thread: "t"}}
	recorded := []snapshot.Record{{ID: "t"}}
	judge(t, point.PointDeletePending, []judgement{
		{name: "deleted whole", scenario: pending, applied: true},
		{name: "kept whole", scenario: pending, snap: snapshot.Snapshot{Threads: placed, Records: recorded}},
		{
			name: "placement gone, record left", scenario: pending, applied: true, intact: point.ErrHalfDeleted,
			snap: snapshot.Snapshot{Records: recorded},
		},
		{
			name: "record gone, placement left", scenario: pending, intact: point.ErrHalfDeleted,
			snap: snapshot.Snapshot{Threads: placed},
		},
	})
}

func TestThreadChange_RunsAgainstADaemon(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		point string
		flag  string
		want  error
	}{
		{name: "a torn move", point: point.PointThreadMove, flag: fakedaemon.FlagTorn, want: world.ErrNoThread},
		{name: "a torn delete", point: point.PointDeletePending, flag: fakedaemon.FlagTorn, want: point.ErrHalfDeleted},
		{name: "a thread already running", point: point.PointDeletePending, flag: fakedaemon.FlagLive, want: world.ErrNotPending},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.ErrorIs(t, runPoint(t, tc.point, tc.flag), tc.want)
		})
	}
}

func TestBranchOut_JudgesTheRestart(t *testing.T) {
	counted := world.Scenario{Thread: "t", Worktrees: 1}
	worktree := snapshot.Folder{Owner: "git"}
	thread := []snapshot.Placement{{Thread: "t"}}
	judge(t, point.PointBranchOut, []judgement{
		{name: "not applied", scenario: counted, snap: snapshot.Snapshot{Folders: []snapshot.Folder{worktree}, Threads: thread}},
		{
			name: "one worktree", scenario: counted, applied: true,
			snap: snapshot.Snapshot{Folders: []snapshot.Folder{worktree, worktree}, Threads: thread},
		},
		{
			name: "two worktrees", scenario: counted, applied: true, intact: snapshot.ErrDuplicate,
			snap: snapshot.Snapshot{Folders: []snapshot.Folder{worktree, worktree, worktree}, Threads: thread},
		},
		{
			name: "thread lost", scenario: counted, applied: true, intact: world.ErrNoThread,
			snap: snapshot.Snapshot{Folders: []snapshot.Folder{worktree, worktree}},
		},
	})
}

func TestNewThread_JudgesTheRestart(t *testing.T) {
	one := world.Scenario{Thread: "t"}
	judge(t, point.PointNewThread, []judgement{
		{name: "created", scenario: one, applied: true, snap: snapshot.Snapshot{Threads: []snapshot.Placement{{Thread: "t"}}}},
		{name: "not created", scenario: one},
		{
			name: "created twice", scenario: one, applied: true, intact: snapshot.ErrDuplicate,
			snap: snapshot.Snapshot{Threads: []snapshot.Placement{{Thread: "t"}, {Thread: "u"}}},
		},
	})
}

func TestNewOwnedThread_JudgesTheRestart(t *testing.T) {
	counted := world.Scenario{Thread: "t", Threads: 1}
	judge(t, point.PointNewOwnedThread, []judgement{
		{name: "not created", scenario: counted, snap: snapshot.Snapshot{Threads: []snapshot.Placement{{Thread: "a"}}}},
		{
			name: "created once", scenario: counted, applied: true,
			snap: snapshot.Snapshot{Threads: []snapshot.Placement{{Thread: "a"}, {Thread: "b"}}},
		},
		{
			name: "created twice", scenario: counted, applied: true, intact: snapshot.ErrDuplicate,
			snap: snapshot.Snapshot{Threads: []snapshot.Placement{{Thread: "a"}, {Thread: "b"}, {Thread: "c"}}},
		},
	})
}

func TestPoints_NameEveryDurableWriteOfTheList(t *testing.T) {
	var names []string
	for _, point := range point.Points(world.Config{}) {
		names = append(names, point.Name)
	}
	require.ElementsMatch(t, []string{
		"new thread",
		"new thread, owner upsert to move",
		"delete of a pending thread, delete to cancel",
		"branch-out",
		"thread move",
		"Delete Space",
		"Delete Repo",
		"Discard",
		"migrate",
		"install",
		"update",
		"disable",
		"uninstall",
	}, names)
}

type judgement struct {
	name     string
	scenario world.Scenario
	snap     snapshot.Snapshot
	applied  bool
	intact   error
}

func judge(
	t *testing.T,
	name string,
	tests []judgement,
) {
	t.Helper()
	config := world.Config{
		Subject: extkit.RerunSubject{ID: "x", Version: "1"},
		Update:  extkit.RerunSubject{ID: "x", Version: "2"},
		Migrate: extkit.RerunSubject{ID: "x", Version: "3"},
	}
	var found world.Point
	for _, candidate := range point.Points(config) {
		if candidate.Name == name {
			found = candidate
		}
	}
	require.Equal(t, name, found.Name)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.applied, found.Applied(tc.scenario, tc.snap))
			require.ErrorIs(t, found.Intact(tc.scenario, tc.snap), tc.intact)
		})
	}
}
