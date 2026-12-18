package fake_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/call"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/clock"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/constraint"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/event"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	fakefs "github.com/char2cs/crowbar/extensions/git/internal/fake/fs"
	fakelog "github.com/char2cs/crowbar/extensions/git/internal/fake/log"
	fakemigration "github.com/char2cs/crowbar/extensions/git/internal/fake/migration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/net"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/operation"
	fakeoperation "github.com/char2cs/crowbar/extensions/git/internal/fake/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/pair"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/process"
	fakeprocess "github.com/char2cs/crowbar/extensions/git/internal/fake/process"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/script"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/setting"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/thread"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/turn"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
)

func TestHostSharesFaultsAcrossFakes(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	host.Faults.Inject(fault.CallStorageSet, fault.NewError(fault.KindFull, "quota"), 1)
	host.Faults.Inject(fault.CallEventsEmit, fault.NewError(fault.KindFull, "outbox"), 1)
	_, err := host.Storage.Set("k", nil, nil)
	requireKind(t, err, fault.KindFull)
	requireKind(t, host.Events.Emit("e", "{}"), fault.KindFull)
}

func TestHostSharesOneClock(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	waitID := host.Calls.Pending(1000, turn.ToolResult{Text: "late"}, "wt")
	requireNoError(t, host.Fs.Write("/w/lock", nil))
	host.Clock.Sleep(time.Second)
	host.Calls.Expire()
	completions := host.Calls.Completions()
	requireEqual(t, len(completions), 1)
	requireEqual(t, completions[0].WaitID, waitID)
	requireEqual(t, completions[0].TimedOut, true)
	lock, err := host.Fs.Stat("/w/lock")
	requireNoError(t, err)
	requireEqual(t, lock.ModifiedMs > 0, true)
}

func TestHostFoldersAllocateUnderRoot(t *testing.T) {
	root := t.TempDir()
	host := fake.NewHost(root)
	path, err := host.Folders.AllocatePath("s1", "feat")
	requireNoError(t, err)
	requireEqual(t, strings.HasPrefix(path, root), true)
}

func TestHostThreadsResolveFolders(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	folder, err := host.Folders.Upsert(repoSpec("s1", "wt:/a"), nil)
	requireNoError(t, err)
	id, err := host.Threads.Create(thread.ThreadSpec{SpaceID: "s1", Folder: "wt:/a"})
	requireNoError(t, err)
	info, err := host.Threads.Get(id)
	requireNoError(t, err)
	requireEqual(t, *info.FolderID, folder.ID)
}

func TestHostRunsRealGitThroughExec(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	child, err := host.Exec.Run(process.Command{Template: "git", Args: []string{"--version"}})
	requireNoError(t, err)
	stdout, _ := child.Output()
	requireEqual(t, strings.HasPrefix(string(stdout), "git version"), true)
}

func newCalls() (
	*call.Calls,
	*clock.Clock,
) {
	clock := clock.NewClock(time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC))
	return call.NewCalls(fault.NewFaults(), clock), clock
}

func TestCallsListByTopic(t *testing.T) {
	calls, _ := newCalls()
	timeout := turn.ToolResult{Text: "timed out"}
	first := calls.Pending(60000, timeout, "wt:/a")
	calls.Pending(60000, timeout, "wt:/b")
	third := calls.Pending(60000, timeout, "wt:/a")
	requireEqual(t, calls.List("wt:/a"), []string{first, third})
}

func TestCallsListOrdersNumericallyPastNine(t *testing.T) {
	calls, _ := newCalls()
	var want []string
	for range 11 {
		want = append(want, calls.Pending(1000, turn.ToolResult{}, "wt"))
	}
	requireEqual(t, calls.List("wt"), want)
}

type settleCase struct {
	name string
	act  func(
		calls *call.Calls,
		waitID string,
	) error
	want call.Completion
}

func (c settleCase) run(t *testing.T) {
	calls, _ := newCalls()
	waitID := calls.Pending(1000, turn.ToolResult{}, "wt")
	requireNoError(t, c.act(calls, waitID))
	requireEqual(t, calls.Completions(), []call.Completion{c.want})
	requireEqual(t, len(calls.List("wt")), 0)
	requireKind(t, c.act(calls, waitID), fault.KindNotFound)
}

func TestCallsCompleteAndFail(t *testing.T) {
	cases := []settleCase{
		{
			name: "complete answers the parked call",
			act: func(
				calls *call.Calls,
				waitID string,
			) error {
				return calls.Complete(waitID, turn.ToolResult{Text: "new comment"})
			},
			want: call.Completion{WaitID: "wait-1", Result: turn.ToolResult{Text: "new comment"}},
		},
		{
			name: "fail answers with a reason",
			act: func(
				calls *call.Calls,
				waitID string,
			) error {
				return calls.Fail(waitID, "git is off")
			},
			want: call.Completion{WaitID: "wait-1", Failure: "git is off"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type expireCase struct {
	name      string
	advance   time.Duration
	wantTimed bool
}

func (c expireCase) run(t *testing.T) {
	calls, clock := newCalls()
	onTimeout := turn.ToolResult{Text: "no new comments"}
	waitID := calls.Pending(60000, onTimeout, "wt")
	clock.Advance(c.advance)
	calls.Expire()
	want := []call.Completion(nil)
	if c.wantTimed {
		want = []call.Completion{{WaitID: waitID, Result: onTimeout, TimedOut: true}}
	}
	requireEqual(t, calls.Completions(), want)
}

func TestCallsExpire(t *testing.T) {
	cases := []expireCase{
		{name: "before the deadline nothing expires", advance: 59 * time.Second},
		{name: "at the deadline the on-timeout result is delivered", advance: 60 * time.Second, wantTimed: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestCallsInjectedFaults(t *testing.T) {
	faults := fault.NewFaults()
	calls := call.NewCalls(faults, clock.NewClock(time.Time{}))
	waitID := calls.Pending(1, turn.ToolResult{}, "wt")
	faults.Inject(fault.CallCallsComplete, fault.NewError(fault.KindUnavailable, "down"), 1)
	faults.Inject(fault.CallCallsFail, fault.NewError(fault.KindUnavailable, "down"), 1)
	requireKind(t, calls.Complete(waitID, turn.ToolResult{}), fault.KindUnavailable)
	requireKind(t, calls.Fail(waitID, "x"), fault.KindUnavailable)
	requireEqual(t, len(calls.List("wt")), 1)
}

func drain(child *process.Child) (chunks []process.Chunk) {
	for {
		chunk, found, err := child.Read()
		if err != nil || !found {
			return chunks
		}
		chunks = append(chunks, chunk)
	}
}

func TestChildReadYieldsChunksInOrder(t *testing.T) {
	chunks := []process.Chunk{{Data: []byte("out")}, {Stderr: true, Data: []byte("err")}}
	child := process.NewChild(chunks, 3)
	requireEqual(t, drain(child), chunks)
	exit, err := child.Wait()
	requireNoError(t, err)
	requireEqual(t, exit, int32(3))
}

func TestChildKill(t *testing.T) {
	child := process.NewChild([]process.Chunk{{Data: []byte("out")}}, 0)
	child.Kill()
	requireEqual(t, len(drain(child)), 0)
	requireEqual(t, child.Killed(), true)
}

func TestChildOutputSplitsStreams(t *testing.T) {
	child := process.NewChild([]process.Chunk{
		{Data: []byte("a")},
		{Stderr: true, Data: []byte("x")},
		{Data: []byte("b")},
	}, 0)
	stdout, stderr := child.Output()
	requireEqual(t, string(stdout), "ab")
	requireEqual(t, string(stderr), "x")
}

func TestClock(t *testing.T) {
	start := time.Date(2026, time.March, 1, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		name      string
		act       func(clock *clock.Clock)
		wantNow   time.Time
		wantSlept []time.Duration
	}{
		{
			name:    "advance moves time without recording a sleep",
			act:     func(clock *clock.Clock) { clock.Advance(time.Minute) },
			wantNow: start.Add(time.Minute),
		},
		{
			name: "sleep moves time instantly and records the pause",
			act: func(clock *clock.Clock) {
				clock.Sleep(150 * time.Millisecond)
				clock.Sleep(150 * time.Millisecond)
			},
			wantNow:   start.Add(300 * time.Millisecond),
			wantSlept: []time.Duration{150 * time.Millisecond, 150 * time.Millisecond},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clock := clock.NewClock(start)
			tc.act(clock)
			requireEqual(t, clock.Now(), tc.wantNow)
			requireEqual(t, clock.Slept(), tc.wantSlept)
		})
	}
}

func TestConstraints(t *testing.T) {
	target := view.Target{Kind: view.TargetFolder, ID: "f1"}
	rule := constraint.Constraint{On: "move", Effect: "deny", Reason: "locked"}
	cases := []struct {
		name string
		act  func(constraints *constraint.Constraints)
		want []constraint.Constraint
	}{
		{
			name: "set stores the rules",
			act:  func(c *constraint.Constraints) { _ = c.Set(target, []constraint.Constraint{rule}) },
			want: []constraint.Constraint{rule},
		},
		{
			name: "set replaces the rules",
			act: func(c *constraint.Constraints) {
				_ = c.Set(target, []constraint.Constraint{rule})
				_ = c.Set(target, nil)
			},
		},
		{
			name: "clear drops the rules",
			act: func(c *constraint.Constraints) {
				_ = c.Set(target, []constraint.Constraint{rule})
				_ = c.Clear(target)
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			constraints := constraint.NewConstraints(fault.NewFaults())
			tc.act(constraints)
			requireEqual(t, constraints.Rules(target), tc.want)
		})
	}
}

func TestConstraintsInjectedFaults(t *testing.T) {
	faults := fault.NewFaults()
	constraints := constraint.NewConstraints(faults)
	target := view.Target{Kind: view.TargetFile, ID: "f1", Path: "a"}
	faults.Inject(fault.CallConstraintsSet, fault.NewError(fault.KindInvalid, "bad"), 1)
	faults.Inject(fault.CallConstraintsClear, fault.NewError(fault.KindInvalid, "bad"), 1)
	requireKind(t, constraints.Set(target, nil), fault.KindInvalid)
	requireKind(t, constraints.Clear(target), fault.KindInvalid)
}

func TestDecorations(t *testing.T) {
	folder := view.Target{Kind: view.TargetFolder, ID: "f1"}
	file := view.Target{Kind: view.TargetFile, ID: "f1", Path: "a.go"}
	badge := decoration.Decoration{Badge: &decoration.Badge{Tone: "positive"}}
	subtitle := decoration.Decoration{Subtitle: &view.Subtitle{Priority: 1}}
	cases := []struct {
		name string
		act  func(decorations *decoration.Decorations)
		want []decoration.Decoration
	}{
		{
			name: "set then get returns the items",
			act:  func(d *decoration.Decorations) { _ = d.Set(folder, "row", []decoration.Decoration{subtitle, badge}) },
			want: []decoration.Decoration{subtitle, badge},
		},
		{
			name: "set replaces the previous items",
			act: func(d *decoration.Decorations) {
				_ = d.Set(folder, "row", []decoration.Decoration{subtitle})
				_ = d.Set(folder, "row", []decoration.Decoration{badge})
			},
			want: []decoration.Decoration{badge},
		},
		{
			name: "targets are independent",
			act:  func(d *decoration.Decorations) { _ = d.Set(file, "row", []decoration.Decoration{badge}) },
		},
		{
			name: "surfaces are independent",
			act:  func(d *decoration.Decorations) { _ = d.Set(folder, "header", []decoration.Decoration{badge}) },
		},
		{
			name: "clear removes the items",
			act: func(d *decoration.Decorations) {
				_ = d.Set(folder, "row", []decoration.Decoration{badge})
				_ = d.Clear(folder, "row")
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			decorations := decoration.NewDecorations(fault.NewFaults())
			tc.act(decorations)
			requireEqual(t, decorations.Get(folder, "row"), tc.want)
		})
	}
}

func TestDecorationsInjectedFaults(t *testing.T) {
	faults := fault.NewFaults()
	decorations := decoration.NewDecorations(faults)
	faults.Inject(fault.CallDecorationsSet, fault.NewError(fault.KindFull, "slots"), 1)
	target := view.Target{Kind: view.TargetSpace, ID: "s1"}
	requireKind(t, decorations.Set(target, "row", nil), fault.KindFull)
	faults.Inject(fault.CallDecorationsClear, fault.NewError(fault.KindUnavailable, "down"), 1)
	requireKind(t, decorations.Clear(target, "row"), fault.KindUnavailable)
}

func requireEqual[T any](
	t *testing.T,
	got T,
	want T,
) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func requireNoError(
	t *testing.T,
	err error,
) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func asFake(
	t *testing.T,
	err error,
) (failure fault.Error) {
	t.Helper()
	if !errors.As(err, &failure) {
		t.Fatalf("error %v is not a fake.Error", err)
	}
	return failure
}

func requireKind(
	t *testing.T,
	err error,
	kind fault.ErrorKind,
) {
	t.Helper()
	requireEqual(t, asFake(t, err).Kind, kind)
}

func requireConflict(
	t *testing.T,
	err error,
	revision uint64,
) {
	t.Helper()
	failure := asFake(t, err)
	requireEqual(t, failure.Kind, fault.KindConflict)
	requireEqual(t, failure.Revision, revision)
}

func TestError(t *testing.T) {
	cases := []struct {
		name         string
		failure      fault.Error
		wantText     string
		wantKind     fault.ErrorKind
		wantRevision uint64
	}{
		{
			name:     "new error carries kind and message",
			failure:  fault.NewError(fault.KindNotFound, "no thread"),
			wantText: "not-found: no thread",
			wantKind: fault.KindNotFound,
		},
		{
			name:         "conflict carries the current revision",
			failure:      fault.Conflict(7),
			wantText:     "conflict: revision 7",
			wantKind:     fault.KindConflict,
			wantRevision: 7,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := asFake(t, tc.failure)
			requireEqual(t, got.Kind, tc.wantKind)
			requireEqual(t, got.Revision, tc.wantRevision)
			requireEqual(t, got.Error(), tc.wantText)
		})
	}
}

func TestEventsEmit(t *testing.T) {
	faults := fault.NewFaults()
	events := event.NewEvents(faults)
	faults.Inject(fault.CallEventsEmit, fault.NewError(fault.KindFull, "outbox"), 1)
	requireKind(t, events.Emit("git.review-changed", "{}"), fault.KindFull)
	requireNoError(t, events.Emit("git.review-changed", `{"worktree":"a"}`))
	requireEqual(t, events.Emitted(), []event.Event{{Name: "git.review-changed", Payload: `{"worktree":"a"}`}})
}

type execCase struct {
	name       string
	command    fakeprocess.Command
	wantStdout string
	wantStderr string
	wantExit   int32
	wantKind   fault.ErrorKind
}

func (c execCase) run(t *testing.T) {
	child, err := fakeprocess.NewExec(fault.NewFaults(), t.TempDir()).Run(c.command)
	if c.wantKind != "" {
		requireKind(t, err, c.wantKind)
		return
	}
	requireNoError(t, err)
	stdout, stderr := child.Output()
	exit, _ := child.Wait()
	requireEqual(t, strings.HasPrefix(string(stdout), c.wantStdout), true)
	requireEqual(t, strings.TrimSpace(string(stderr)), c.wantStderr)
	requireEqual(t, exit, c.wantExit)
}

func TestExecRunsRealCommands(t *testing.T) {
	timeout := uint32(50)
	env := []pair.Pair{{Key: "FIXTURE", Value: "yes"}}
	cases := []execCase{
		{name: "stdout and success", command: fakeprocess.Command{Template: "git", Args: []string{"--version"}}, wantStdout: "git version"},
		{name: "stdin reaches the process", command: fakeprocess.Command{Template: "cat", Stdin: []byte("piped")}, wantStdout: "piped"},
		{name: "environment is passed", command: fakeprocess.Command{Template: "sh", Args: []string{"-c", "printf %s \"$FIXTURE\""}, Env: env}, wantStdout: "yes"},
		{name: "cwd is honoured", command: fakeprocess.Command{Template: "pwd", Cwd: "/"}, wantStdout: "/"},
		{name: "non-zero exit is a result not an error", command: fakeprocess.Command{Template: "sh", Args: []string{"-c", "echo bad >&2; exit 3"}}, wantStderr: "bad", wantExit: 3},
		{name: "missing binary is unavailable", command: fakeprocess.Command{Template: "crowbar-no-such-binary"}, wantKind: fault.KindUnavailable},
		{name: "deadline is a timeout", command: fakeprocess.Command{Template: "sh", Args: []string{"-c", "while :; do :; done"}, TimeoutMs: &timeout}, wantKind: fault.KindTimeout},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestExecRecordsCommandsAndHonoursFaults(t *testing.T) {
	faults := fault.NewFaults()
	process := fakeprocess.NewExec(faults, t.TempDir())
	faults.Inject(fault.CallProcessRun, fault.NewError(fault.KindDeniedRefused, "grant"), 1)
	_, err := process.Run(fakeprocess.Command{Template: "git"})
	requireKind(t, err, fault.KindDeniedRefused)
	command := fakeprocess.Command{Template: "git", Args: []string{"--version"}}
	_, err = process.Run(command)
	requireNoError(t, err)
	requireEqual(t, process.Commands(), []fakeprocess.Command{command})
}

func countTrips(
	faults *fault.Faults,
	call fault.CallName,
	trips int,
) (failed int) {
	for range trips {
		if faults.Trip(call) != nil {
			failed++
		}
	}
	return failed
}

func TestFaultsTrip(t *testing.T) {
	failure := fault.NewError(fault.KindFailed, "boom")
	cases := []struct {
		name      string
		times     int
		trips     int
		wantFails int
	}{
		{name: "nothing injected never fails", times: 0, trips: 3, wantFails: 0},
		{name: "one injected fails once", times: 1, trips: 3, wantFails: 1},
		{name: "three injected fail three times", times: 3, trips: 5, wantFails: 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			faults := fault.NewFaults()
			faults.Inject(fault.CallStorageSet, failure, tc.times)
			requireEqual(t, countTrips(faults, fault.CallStorageSet, tc.trips), tc.wantFails)
		})
	}
}

func TestFaultsTripIsPerCall(t *testing.T) {
	faults := fault.NewFaults()
	faults.Inject(fault.CallStorageSet, fault.NewError(fault.KindFull, "quota"), 1)
	requireNoError(t, faults.Trip(fault.CallStorageGet))
	requireKind(t, faults.Trip(fault.CallStorageSet), fault.KindFull)
}

func repoSpec(
	space string,
	key string,
) folder.FolderSpec {
	return folder.FolderSpec{SpaceID: space, Key: key, Style: folder.Style{Label: key}, State: folder.FolderState{Phase: folder.PhaseReady}}
}

func newFolders(t *testing.T) *folder.Folders {
	t.Helper()
	return folder.NewFolders(fault.NewFaults(), t.TempDir())
}

func upsertAll(
	t *testing.T,
	folders *folder.Folders,
	specs ...folder.FolderSpec,
) {
	t.Helper()
	for _, spec := range specs {
		_, err := folders.Upsert(spec, nil)
		requireNoError(t, err)
	}
}

type upsertCase struct {
	name         string
	seed         bool
	expectedRev  *uint64
	wantRev      uint64
	wantConflict uint64
}

func (c upsertCase) run(t *testing.T) {
	folders := newFolders(t)
	if c.seed {
		upsertAll(t, folders, repoSpec("s1", "repo:/a"))
	}
	folder, err := folders.Upsert(repoSpec("s1", "repo:/a"), c.expectedRev)
	if c.wantConflict != 0 {
		requireConflict(t, err, c.wantConflict)
		return
	}
	requireNoError(t, err)
	requireEqual(t, folder.Rev, c.wantRev)
	requireEqual(t, folder.ID, "folder-1")
}

func TestFoldersUpsert(t *testing.T) {
	cases := []upsertCase{
		{name: "first upsert creates revision one", wantRev: 1},
		{name: "upsert at current revision bumps it", seed: true, expectedRev: revision(1), wantRev: 2},
		{name: "upsert requiring absence creates", expectedRev: revision(0), wantRev: 1},
		{name: "stale revision conflicts", seed: true, expectedRev: revision(4), wantConflict: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestFoldersListIsPerSpaceAndOrdered(t *testing.T) {
	folders := newFolders(t)
	upsertAll(t, folders, repoSpec("s1", "b"), repoSpec("s2", "z"), repoSpec("s1", "a"))
	listed, err := folders.List("s1")
	requireNoError(t, err)
	var keys []string
	for _, folder := range listed {
		keys = append(keys, folder.Spec.Key)
	}
	requireEqual(t, keys, []string{"a", "b"})
}

func TestFoldersRemove(t *testing.T) {
	folders := newFolders(t)
	upsertAll(t, folders, repoSpec("s1", "a"))
	requireNoError(t, folders.Remove("s1", "a"))
	_, found := folders.Find("s1", "a")
	requireEqual(t, found, false)
	requireKind(t, folders.Remove("s1", "a"), fault.KindNotFound)
}

func TestFoldersAllocatePathNeverRepeats(t *testing.T) {
	root := t.TempDir()
	folders := folder.NewFolders(fault.NewFaults(), root)
	var paths []string
	for _, hint := range []string{"feat-x", "feat-x", "fix"} {
		path, err := folders.AllocatePath("s1", hint)
		requireNoError(t, err)
		paths = append(paths, strings.TrimPrefix(path, root+"/"))
	}
	requireEqual(t, paths, []string{"feat-x.1", "feat-x.2", "fix.1"})
	recorded := folders.Allocations()
	requireEqual(t, len(recorded), 3)
	requireEqual(t, recorded[1].Hint, "feat-x")
	requireEqual(t, recorded[1].SpaceID, "s1")
}

func TestFoldersPutIconIsContentAddressed(t *testing.T) {
	folders := newFolders(t)
	first, err := folders.PutIcon([]byte("png"))
	requireNoError(t, err)
	second, _ := folders.PutIcon([]byte("png"))
	other, _ := folders.PutIcon([]byte("jpg"))
	stored, found := folders.Icon(first)
	requireEqual(t, first, second)
	requireEqual(t, first == other, false)
	requireEqual(t, strings.HasPrefix(first, "image:"), true)
	requireEqual(t, found, true)
	requireEqual(t, string(stored), "png")
}

func TestFoldersSetIgnorePatterns(t *testing.T) {
	folders := newFolders(t)
	requireKind(t, folders.SetIgnorePatterns("s1", "missing", []string{"*.o"}), fault.KindNotFound)
	upsertAll(t, folders, repoSpec("s1", "a"))
	requireNoError(t, folders.SetIgnorePatterns("s1", "a", []string{"node_modules/", "*.log"}))
	requireEqual(t, folders.IgnorePatterns("s1", "a"), []string{"node_modules/", "*.log"})
}

func TestFoldersInjectedFaults(t *testing.T) {
	faults := fault.NewFaults()
	folders := folder.NewFolders(faults, t.TempDir())
	faults.Inject(fault.CallFoldersUpsert, fault.NewError(fault.KindFull, "quota"), 1)
	_, err := folders.Upsert(repoSpec("s1", "a"), nil)
	requireKind(t, err, fault.KindFull)
	_, found := folders.Find("s1", "a")
	requireEqual(t, found, false)
}

func newFs() (
	*fakefs.Fs,
	*clock.Clock,
) {
	clock := clock.NewClock(time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC))
	return fakefs.NewFs(fault.NewFaults(), clock), clock
}

func TestFsReadWindow(t *testing.T) {
	cases := []struct {
		name   string
		offset uint64
		length uint32
		want   string
	}{
		{name: "whole file", length: 100, want: "hello world"},
		{name: "prefix", length: 5, want: "hello"},
		{name: "middle", offset: 6, length: 3, want: "wor"},
		{name: "past the end", offset: 50, length: 5, want: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fs, _ := newFs()
			requireNoError(t, fs.Write("/w/a.txt", []byte("hello world")))
			got, err := fs.Read("/w/a.txt", tc.offset, tc.length)
			requireNoError(t, err)
			requireEqual(t, string(got), tc.want)
		})
	}
}

func TestFsMissingPathsAreNotFound(t *testing.T) {
	fs, _ := newFs()
	requireNoError(t, fs.Mkdir("/w"))
	_, readMissing := fs.Read("/w/none", 0, 1)
	_, readDir := fs.Read("/w", 0, 1)
	_, list := fs.List("/none")
	_, stat := fs.Stat("/none")
	cases := map[string]error{
		"read":             readMissing,
		"read a directory": readDir,
		"list":             list,
		"stat":             stat,
		"remove":           fs.Remove("/none", fakefs.DepthTree),
		"rename":           fs.Rename("/none", "/other"),
	}
	for name, err := range cases {
		t.Run(name, func(t *testing.T) {
			requireKind(t, err, fault.KindNotFound)
		})
	}
}

func TestFsListAndStat(t *testing.T) {
	fs, clock := newFs()
	requireNoError(t, fs.Write("/w/.git/index.lock", nil))
	clock.Advance(11 * time.Second)
	requireNoError(t, fs.Write("/w/b.txt", []byte("bb")))
	listed, err := fs.List("/w")
	requireNoError(t, err)
	var names []string
	for _, entry := range listed {
		names = append(names, entry.Name)
	}
	requireEqual(t, names, []string{".git", "b.txt"})
	lock, _ := fs.Stat("/w/.git/index.lock")
	file, _ := fs.Stat("/w/b.txt")
	dir, _ := fs.Stat("/w/.git")
	requireEqual(t, file.Size, uint64(2))
	requireEqual(t, file.Dir, false)
	requireEqual(t, dir.Dir, true)
	requireEqual(t, file.ModifiedMs-lock.ModifiedMs, uint64(11000))
}

type removeCase struct {
	name     string
	path     string
	depth    fakefs.Depth
	wantKind fault.ErrorKind
	wantGone []string
	wantKept []string
}

func (c removeCase) run(t *testing.T) {
	fs, _ := newFs()
	requireNoError(t, fs.Write("/w/a.txt", []byte("a")))
	requireNoError(t, fs.Write("/w/d/x", []byte("x")))
	err := fs.Remove(c.path, c.depth)
	for _, gone := range c.wantGone {
		_, statErr := fs.Stat(gone)
		requireKind(t, statErr, fault.KindNotFound)
	}
	for _, kept := range c.wantKept {
		_, statErr := fs.Stat(kept)
		requireNoError(t, statErr)
	}
	if c.wantKind != "" {
		requireKind(t, err, c.wantKind)
		return
	}
	requireNoError(t, err)
}

func TestFsRemove(t *testing.T) {
	cases := []removeCase{
		{name: "a file", path: "/w/a.txt", depth: fakefs.DepthSingle, wantGone: []string{"/w/a.txt"}, wantKept: []string{"/w/d/x"}},
		{name: "a non-empty directory at single depth fails", path: "/w/d", depth: fakefs.DepthSingle, wantKind: fault.KindFailed, wantKept: []string{"/w/d", "/w/d/x"}},
		{name: "a directory tree", path: "/w/d", depth: fakefs.DepthTree, wantGone: []string{"/w/d", "/w/d/x"}, wantKept: []string{"/w/a.txt"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestFsRenameMovesSubtrees(t *testing.T) {
	fs, _ := newFs()
	requireNoError(t, fs.Write("/w/old/f", []byte("data")))
	requireNoError(t, fs.Rename("/w/old", "/w/new"))
	moved, err := fs.Read("/w/new/f", 0, 10)
	requireNoError(t, err)
	requireEqual(t, string(moved), "data")
	_, oldErr := fs.Stat("/w/old")
	requireKind(t, oldErr, fault.KindNotFound)
}

func TestFsInjectedFaults(t *testing.T) {
	faults := fault.NewFaults()
	fs := fakefs.NewFs(faults, clock.NewClock(time.Time{}))
	faults.Inject(fault.CallFsWrite, fault.NewError(fault.KindDeniedNeedsApproval, "fs:read-write"), 1)
	requireKind(t, fs.Write("/w/a", nil), fault.KindDeniedNeedsApproval)
	_, err := fs.Stat("/w/a")
	requireKind(t, err, fault.KindNotFound)
}

func TestHermeticEnvIsolatesProcessesFromTheUser(t *testing.T) {
	home := t.TempDir()
	process := fakeprocess.NewExec(fault.NewFaults(), home)
	cases := []struct {
		name     string
		variable string
		want     string
	}{
		{name: "home is the temp home", variable: "HOME", want: home},
		{name: "global git config is off", variable: "GIT_CONFIG_GLOBAL", want: "/dev/null"},
		{name: "system git config is off", variable: "GIT_CONFIG_NOSYSTEM", want: "1"},
		{name: "prompts are off", variable: "GIT_TERMINAL_PROMPT", want: "0"},
		{name: "locale is fixed", variable: "LC_ALL", want: "C"},
		{name: "author is fixed", variable: "GIT_AUTHOR_EMAIL", want: "test@example.com"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			child, err := process.Run(fakeprocess.Command{Template: "sh", Args: []string{"-c", "printf %s \"$" + tc.variable + "\""}})
			requireNoError(t, err)
			stdout, _ := child.Output()
			requireEqual(t, strings.TrimSpace(string(stdout)), tc.want)
		})
	}
}

func TestLogWriteKeepsEntriesInOrder(t *testing.T) {
	log := fakelog.NewLog()
	log.Write(fakelog.LevelInfo, "fetched")
	log.Write(fakelog.LevelError, "boom")
	requireEqual(t, log.Entries(), []fakelog.LogEntry{
		{Level: fakelog.LevelInfo, Message: "fetched"},
		{Level: fakelog.LevelError, Message: "boom"},
	})
}

func TestLogStatusReplacesThePreviousLines(t *testing.T) {
	log := fakelog.NewLog()
	log.Status([]fakelog.StatusLine{{Tone: "positive", Text: "gh ready"}, {Tone: "warning", Text: "glab missing"}})
	log.Status([]fakelog.StatusLine{{Tone: "positive", Text: "gh ready"}})
	requireEqual(t, log.CurrentStatus(), []fakelog.StatusLine{{Tone: "positive", Text: "gh ready"}})
}

func TestMigrationHandoff(t *testing.T) {
	faults := fault.NewFaults()
	migration := fakemigration.NewMigration(faults)
	empty, err := migration.Handoff()
	requireNoError(t, err)
	requireEqual(t, len(empty), 0)
	entry := fakemigration.HandoffEntry{Name: "review/threads", Data: []byte("[]")}
	migration.Provide(entry)
	got, err := migration.Handoff()
	requireNoError(t, err)
	requireEqual(t, got, []fakemigration.HandoffEntry{entry})
	faults.Inject(fault.CallMigrationHandoff, fault.NewError(fault.KindUnavailable, "no handoff"), 1)
	_, err = migration.Handoff()
	requireKind(t, err, fault.KindUnavailable)
}

type fetchCase struct {
	name     string
	request  net.NetRequest
	want     net.NetResponse
	wantKind fault.ErrorKind
}

func (c fetchCase) run(t *testing.T) {
	network := net.NewNet(fault.NewFaults())
	network.Respond("GET", "https://api.github.com/repos/a/b", net.NetResponse{Status: 200, Body: []byte("{}")})
	got, err := network.Fetch(c.request)
	requireEqual(t, network.Requests(), []net.NetRequest{c.request})
	if c.wantKind != "" {
		requireKind(t, err, c.wantKind)
		return
	}
	requireNoError(t, err)
	requireEqual(t, got, c.want)
}

func TestNetFetch(t *testing.T) {
	cases := []fetchCase{
		{
			name:    "routed request gets its response",
			request: net.NetRequest{Method: "GET", URL: "https://api.github.com/repos/a/b"},
			want:    net.NetResponse{Status: 200, Body: []byte("{}")},
		},
		{
			name:     "other method is unrouted",
			request:  net.NetRequest{Method: "POST", URL: "https://api.github.com/repos/a/b"},
			wantKind: fault.KindUnavailable,
		},
		{
			name:     "other url is unrouted",
			request:  net.NetRequest{Method: "GET", URL: "https://example.com"},
			wantKind: fault.KindUnavailable,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestNetInjectedFault(t *testing.T) {
	faults := fault.NewFaults()
	network := net.NewNet(faults)
	faults.Inject(fault.CallNetFetch, fault.NewError(fault.KindTimeout, "slow"), 1)
	_, err := network.Fetch(net.NetRequest{})
	requireKind(t, err, fault.KindTimeout)
	requireEqual(t, len(network.Requests()), 0)
}

func startOperation(
	t *testing.T,
	faults *fault.Faults,
) *fakeoperation.Operation {
	t.Helper()
	operation, err := fakeoperation.NewOperations(faults).Start("git.merge", "Merging", nil, nil)
	requireNoError(t, err)
	return operation
}

func TestOperationSavedState(t *testing.T) {
	operation := startOperation(t, fault.NewFaults())
	_, saved := operation.SavedState()
	requireEqual(t, saved, false)
	operation.SaveState(`{"checked":true}`)
	operation.SaveState(`{"checked":true,"removed":1}`)
	state, saved := operation.SavedState()
	requireEqual(t, saved, true)
	requireEqual(t, state, `{"checked":true,"removed":1}`)
}

func TestOperationProgress(t *testing.T) {
	operation := startOperation(t, fault.NewFaults())
	half := uint8(50)
	operation.Progress(&half, "half")
	operation.Progress(nil, "working")
	requireEqual(t, operation.Updates(), []fakeoperation.ProgressUpdate{{Percent: &half, Text: "half"}, {Text: "working"}})
}

func TestOperationCancel(t *testing.T) {
	operation := startOperation(t, fault.NewFaults())
	requireEqual(t, operation.Cancelled(), false)
	operation.Cancel()
	requireEqual(t, operation.Cancelled(), true)
}

func TestOperationFinishRecordsTheOutcome(t *testing.T) {
	cases := []struct {
		name    string
		outcome fakeoperation.Outcome
	}{
		{name: "success", outcome: fakeoperation.Outcome{Succeeded: true, Text: "merged"}},
		{name: "failure", outcome: fakeoperation.Outcome{Text: "conflict"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			operation := startOperation(t, fault.NewFaults())
			requireNoError(t, operation.Finish(tc.outcome))
			got, finished := operation.Result()
			requireEqual(t, finished, true)
			requireEqual(t, got, tc.outcome)
		})
	}
}

func TestOperationFinishTwiceIsInvalid(t *testing.T) {
	operation := startOperation(t, fault.NewFaults())
	requireNoError(t, operation.Finish(fakeoperation.Outcome{Succeeded: true}))
	requireKind(t, operation.Finish(fakeoperation.Outcome{Text: "late"}), fault.KindInvalid)
	got, _ := operation.Result()
	requireEqual(t, got.Succeeded, true)
}

func TestOperationFinishFault(t *testing.T) {
	faults := fault.NewFaults()
	operation := startOperation(t, faults)
	faults.Inject(fault.CallOperationFinish, fault.NewError(fault.KindUnavailable, "down"), 1)
	requireKind(t, operation.Finish(fakeoperation.Outcome{Succeeded: true}), fault.KindUnavailable)
	_, finished := operation.Result()
	requireEqual(t, finished, false)
}

func TestOperationsStart(t *testing.T) {
	operations := operation.NewOperations(fault.NewFaults())
	folder, thread := "repo:/a", "thread-1"
	first, err := operations.Start("git.merge", "Merging", &folder, &thread)
	requireNoError(t, err)
	second, err := operations.Start("git.discard", "Discarding", nil, nil)
	requireNoError(t, err)
	requireEqual(t, first.ID(), "operation-1")
	requireEqual(t, second.ID(), "operation-2")
	requireEqual(t, first.Kind(), "git.merge")
	requireEqual(t, first.Label(), "Merging")
	requireEqual(t, *first.Folder(), folder)
	requireEqual(t, *first.Thread(), thread)
	requireEqual(t, operations.Started(), []*operation.Operation{first, second})
}

func TestOperationsStartFault(t *testing.T) {
	faults := fault.NewFaults()
	faults.Inject(fault.CallOperationsStart, fault.NewError(fault.KindFull, "slots"), 1)
	operations := operation.NewOperations(faults)
	_, err := operations.Start("k", "l", nil, nil)
	requireKind(t, err, fault.KindFull)
	requireEqual(t, len(operations.Started()), 0)
}

func TestScriptedConsumesStepsOncePerMatch(t *testing.T) {
	scripted := script.NewScripted(fault.NewFaults())
	scripted.Script(
		script.Step{Template: "git", Args: []string{"fetch"}, Stdout: "first"},
		script.Step{Template: "git", Args: []string{"fetch"}, Stdout: "second"},
	)
	fetch := process.Command{Template: "git", Args: []string{"fetch"}}
	var outputs []string
	for range 2 {
		child, err := scripted.Run(fetch)
		requireNoError(t, err)
		stdout, _ := child.Output()
		outputs = append(outputs, string(stdout))
	}
	requireEqual(t, outputs, []string{"first", "second"})
	requireEqual(t, len(scripted.Unused()), 0)
	_, err := scripted.Run(fetch)
	requireKind(t, err, fault.KindInvalid)
}

func TestScriptedStepFailure(t *testing.T) {
	scripted := script.NewScripted(fault.NewFaults())
	timeout := fault.NewError(fault.KindTimeout, "fetch")
	scripted.Script(script.Step{Template: "git", Failure: &timeout})
	_, err := scripted.Run(process.Command{Template: "git"})
	requireKind(t, err, fault.KindTimeout)
}

func TestScriptedRecordsCommandsAndUnusedSteps(t *testing.T) {
	scripted := script.NewScripted(fault.NewFaults())
	scripted.Script(script.Step{Template: "gh", Args: []string{"pr", "list"}})
	command := process.Command{Template: "git", Args: []string{"status"}, Cwd: "/w"}
	_, err := scripted.Run(command)
	requireKind(t, err, fault.KindInvalid)
	requireEqual(t, scripted.Commands(), []process.Command{command})
	requireEqual(t, len(scripted.Unused()), 1)
}

func TestScriptedInjectedFault(t *testing.T) {
	faults := fault.NewFaults()
	scripted := script.NewScripted(faults)
	faults.Inject(fault.CallProcessRun, fault.NewError(fault.KindDeniedNeedsApproval, "process:git"), 1)
	_, err := scripted.Run(process.Command{Template: "git"})
	requireKind(t, err, fault.KindDeniedNeedsApproval)
	requireEqual(t, len(scripted.Commands()), 0)
}

func TestSettingsGet(t *testing.T) {
	cases := []struct {
		name      string
		key       string
		wantValue string
		wantFound bool
	}{
		{name: "stored key", key: "forge.poll", wantValue: "true", wantFound: true},
		{name: "unset key", key: "other"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			settings := setting.NewSettings()
			settings.Put("forge.poll", "true")
			value, found := settings.Get(tc.key)
			requireEqual(t, value, tc.wantValue)
			requireEqual(t, found, tc.wantFound)
		})
	}
}

func TestStepAnswersOnlyTheExactCommand(t *testing.T) {
	step := script.Step{Template: "git", Args: []string{"status", "--porcelain=v2"}, Stdout: "ok"}
	cases := []struct {
		name    string
		command process.Command
		want    bool
	}{
		{name: "same template and args", command: process.Command{Template: "git", Args: []string{"status", "--porcelain=v2"}}, want: true},
		{name: "other template", command: process.Command{Template: "gh", Args: []string{"status", "--porcelain=v2"}}},
		{name: "other args", command: process.Command{Template: "git", Args: []string{"status"}}},
		{name: "extra args", command: process.Command{Template: "git", Args: []string{"status", "--porcelain=v2", "-z"}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			scripted := script.NewScripted(fault.NewFaults())
			scripted.Script(step)
			_, err := scripted.Run(tc.command)
			requireEqual(t, err == nil, tc.want)
		})
	}
}

func TestStepOutputBecomesChunks(t *testing.T) {
	cases := []struct {
		name       string
		step       script.Step
		wantStdout string
		wantStderr string
		wantExit   int32
	}{
		{name: "stdout only", step: script.Step{Template: "git", Stdout: "out"}, wantStdout: "out"},
		{name: "stderr and exit code", step: script.Step{Template: "git", Stderr: "fatal", Exit: 128}, wantStderr: "fatal", wantExit: 128},
		{name: "silent success", step: script.Step{Template: "git"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			scripted := script.NewScripted(fault.NewFaults())
			scripted.Script(tc.step)
			child, err := scripted.Run(process.Command{Template: "git"})
			requireNoError(t, err)
			stdout, stderr := child.Output()
			exit, _ := child.Wait()
			requireEqual(t, string(stdout), tc.wantStdout)
			requireEqual(t, string(stderr), tc.wantStderr)
			requireEqual(t, exit, tc.wantExit)
		})
	}
}

func revision(value uint64) *uint64 {
	return &value
}

func seededStorage(
	t *testing.T,
	faults *fault.Faults,
) *storage.Storage {
	t.Helper()
	storage := storage.NewStorage(faults)
	_, err := storage.Set("k", []byte("old"), nil)
	requireNoError(t, err)
	return storage
}

type setCase struct {
	name         string
	seed         bool
	ifRevision   *uint64
	wantRevision uint64
	wantConflict uint64
}

func (c setCase) run(t *testing.T) {
	storage := storage.NewStorage(fault.NewFaults())
	if c.seed {
		storage = seededStorage(t, fault.NewFaults())
	}
	got, err := storage.Set("k", []byte("new"), c.ifRevision)
	if c.wantConflict != 0 {
		requireConflict(t, err, c.wantConflict)
		return
	}
	requireNoError(t, err)
	requireEqual(t, got, c.wantRevision)
}

func TestStorageSet(t *testing.T) {
	cases := []setCase{
		{name: "create without condition", wantRevision: 1},
		{name: "create requiring absence", ifRevision: revision(0), wantRevision: 1},
		{name: "update at current revision", seed: true, ifRevision: revision(1), wantRevision: 2},
		{name: "update unconditionally", seed: true, wantRevision: 2},
		{name: "stale revision conflicts with the current one", seed: true, ifRevision: revision(5), wantConflict: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestStorageGetReturnsACopy(t *testing.T) {
	storage := seededStorage(t, fault.NewFaults())
	entry, found, err := storage.Get("k")
	requireNoError(t, err)
	requireEqual(t, found, true)
	entry.Value[0] = 'X'
	again, _, _ := storage.Get("k")
	requireEqual(t, string(again.Value), "old")
}

func TestStorageRaceWriteInjectsConflict(t *testing.T) {
	storage := seededStorage(t, fault.NewFaults())
	entry, _, err := storage.Get("k")
	requireNoError(t, err)
	storage.RaceWrite("k", []byte("competing"))
	_, err = storage.Set("k", []byte("mine"), revision(entry.Revision))
	requireConflict(t, err, 2)
	reread, _, err := storage.Get("k")
	requireNoError(t, err)
	requireEqual(t, string(reread.Value), "competing")
	_, err = storage.Set("k", []byte("merged"), revision(reread.Revision))
	requireNoError(t, err)
}

type deleteCase struct {
	name         string
	ifRevision   *uint64
	wantConflict uint64
	wantFound    bool
}

func (c deleteCase) run(t *testing.T) {
	storage := seededStorage(t, fault.NewFaults())
	err := storage.Delete("k", c.ifRevision)
	_, found, _ := storage.Get("k")
	requireEqual(t, found, c.wantFound)
	if c.wantConflict != 0 {
		requireConflict(t, err, c.wantConflict)
		return
	}
	requireNoError(t, err)
}

func TestStorageDelete(t *testing.T) {
	cases := []deleteCase{
		{name: "unconditional delete"},
		{name: "delete at current revision", ifRevision: revision(1)},
		{name: "stale delete conflicts and keeps the entry", ifRevision: revision(9), wantConflict: 1, wantFound: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type batchCase struct {
	name         string
	ops          []storage.StorageOp
	wantConflict uint64
	wantKeys     []string
}

func (c batchCase) run(t *testing.T) {
	storage := seededStorage(t, fault.NewFaults())
	err := storage.Batch(c.ops)
	keys, _ := storage.List("")
	requireEqual(t, keys, c.wantKeys)
	if c.wantConflict != 0 {
		requireConflict(t, err, c.wantConflict)
		return
	}
	requireNoError(t, err)
}

func TestStorageBatch(t *testing.T) {
	cases := []batchCase{
		{
			name:     "all operations apply together",
			ops:      []storage.StorageOp{storage.SetOp("b", []byte("2"), nil), storage.DeleteOp("k", nil)},
			wantKeys: []string{"b"},
		},
		{
			name:         "one conflicting operation applies nothing",
			ops:          []storage.StorageOp{storage.SetOp("b", []byte("2"), nil), storage.SetOp("k", []byte("x"), revision(9))},
			wantConflict: 1,
			wantKeys:     []string{"k"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestStorageListFiltersByPrefixInOrder(t *testing.T) {
	storage := storage.NewStorage(fault.NewFaults())
	for _, key := range []string{"review/b", "viewed/a", "review/a"} {
		_, err := storage.Set(key, nil, nil)
		requireNoError(t, err)
	}
	keys, err := storage.List("review/")
	requireNoError(t, err)
	requireEqual(t, keys, []string{"review/a", "review/b"})
}

func TestStorageBlobs(t *testing.T) {
	storage := storage.NewStorage(fault.NewFaults())
	requireNoError(t, storage.BlobPut("logo/a", []byte("png")))
	data, found, err := storage.BlobGet("logo/a")
	requireNoError(t, err)
	requireEqual(t, string(data), "png")
	requireEqual(t, found, true)
	keys, err := storage.BlobList("logo/")
	requireNoError(t, err)
	requireEqual(t, keys, []string{"logo/a"})
	requireNoError(t, storage.BlobDelete("logo/a"))
	_, found, _ = storage.BlobGet("logo/a")
	requireEqual(t, found, false)
}

func TestStorageInjectedFaults(t *testing.T) {
	faults := fault.NewFaults()
	storage := storage.NewStorage(faults)
	faults.Inject(fault.CallStorageGet, fault.NewError(fault.KindUnavailable, "down"), 1)
	_, _, err := storage.Get("k")
	requireKind(t, err, fault.KindUnavailable)
	_, _, err = storage.Get("k")
	requireNoError(t, err)
}

func newThreads(t *testing.T) (
	*thread.Threads,
	*folder.Folders,
) {
	t.Helper()
	folders := newFolders(t)
	return thread.NewThreads(fault.NewFaults(), folders), folders
}

func createIn(
	t *testing.T,
	threads *thread.Threads,
	folder string,
) string {
	t.Helper()
	id, err := threads.Create(thread.ThreadSpec{SpaceID: "s1", Folder: folder})
	requireNoError(t, err)
	return id
}

func TestThreadsCreateAndGet(t *testing.T) {
	threads, folders := newThreads(t)
	folder, err := folders.Upsert(repoSpec("s1", "wt:/a"), nil)
	requireNoError(t, err)
	prompt, provider := "fix the bug", "claude"
	id, err := threads.Create(thread.ThreadSpec{SpaceID: "s1", Folder: "wt:/a", Prompt: &prompt, Provider: &provider})
	requireNoError(t, err)
	requireEqual(t, id, "thread-1")
	info, err := threads.Get(id)
	requireNoError(t, err)
	requireEqual(t, info, thread.ThreadInfo{ID: id, SpaceID: "s1", FolderID: &folder.ID, Title: prompt, Provider: provider, State: "pending"})
}

func TestThreadsListByFolder(t *testing.T) {
	threads, _ := newThreads(t)
	for _, folder := range []string{"a", "b", "a"} {
		createIn(t, threads, folder)
	}
	listed, err := threads.List("a")
	requireNoError(t, err)
	var ids []string
	for _, info := range listed {
		ids = append(ids, info.ID)
	}
	requireEqual(t, ids, []string{"thread-1", "thread-3"})
}

func TestThreadsMove(t *testing.T) {
	threads, _ := newThreads(t)
	id := createIn(t, threads, "a")
	prepare := "git.prepare"
	requireNoError(t, threads.Move(id, "b", &prepare, nil))
	inA, _ := threads.List("a")
	inB, _ := threads.List("b")
	requireEqual(t, len(inA), 0)
	requireEqual(t, len(inB), 1)
	requireEqual(t, threads.Moves(), []thread.ThreadMove{{ID: id, Folder: "b", Prepare: &prepare}})
}

func TestThreadsPostAndDelete(t *testing.T) {
	threads, _ := newThreads(t)
	id := createIn(t, threads, "a")
	requireNoError(t, threads.Post(id, "hello"))
	requireEqual(t, threads.Posts(), []thread.ThreadPost{{ID: id, Text: "hello"}})
	requireNoError(t, threads.Delete(id))
	_, err := threads.Get(id)
	requireKind(t, err, fault.KindNotFound)
	requireEqual(t, createIn(t, threads, "a") == id, false)
}

func TestThreadsUnknownIDIsNotFound(t *testing.T) {
	threads, _ := newThreads(t)
	_, get := threads.Get("nope")
	cases := map[string]error{
		"get":    get,
		"move":   threads.Move("nope", "a", nil, nil),
		"post":   threads.Post("nope", "x"),
		"delete": threads.Delete("nope"),
	}
	for name, err := range cases {
		t.Run(name, func(t *testing.T) {
			requireKind(t, err, fault.KindNotFound)
		})
	}
}

func TestThreadsSeedKeepsGivenState(t *testing.T) {
	threads, _ := newThreads(t)
	turn := turn.TurnInfo{ID: "turn-1", Status: "running"}
	threads.Seed(thread.ThreadInfo{ID: "t9", SpaceID: "s1", State: "running", LastTurn: &turn}, "a")
	info, err := threads.Get("t9")
	requireNoError(t, err)
	requireEqual(t, info.State, "running")
	requireEqual(t, info.LastTurn.ID, "turn-1")
}

func TestThreadsInjectedFaults(t *testing.T) {
	faults := fault.NewFaults()
	threads := thread.NewThreads(faults, folder.NewFolders(faults, t.TempDir()))
	faults.Inject(fault.CallThreadsCreate, fault.NewError(fault.KindFull, "quota"), 1)
	_, err := threads.Create(thread.ThreadSpec{})
	requireKind(t, err, fault.KindFull)
	_, err = threads.Create(thread.ThreadSpec{})
	requireNoError(t, err)
}
