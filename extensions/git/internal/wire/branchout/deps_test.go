package branchout_test

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	"go.bytecodealliance.org/cm"

	witoperations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/operations"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout"
	domainnotice "github.com/char2cs/crowbar/extensions/git/internal/branchout/notice"
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	style "github.com/char2cs/crowbar/extensions/git/internal/host/folder/style"
	hostoperation "github.com/char2cs/crowbar/extensions/git/internal/host/operation"
	state "github.com/char2cs/crowbar/extensions/git/internal/host/thread/state"
	turn "github.com/char2cs/crowbar/extensions/git/internal/host/thread/turn"
	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	veto "github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/branchout"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
	port "github.com/char2cs/crowbar/extensions/git/internal/worktree/port"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/folder"
	domainoperation "github.com/char2cs/crowbar/extensions/git/tests/fake/operation"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/process"
	domainthread "github.com/char2cs/crowbar/extensions/git/tests/fake/thread"
	domainturn "github.com/char2cs/crowbar/extensions/git/tests/fake/turn"
)

func TestCutThroughTheWiredDepsMakesTheBranchInANewWorktree(t *testing.T) {
	r := newRig(t)
	key, path := r.queue()
	if _, err := branchout.New(r.deps()).Cut(r.call(), cutValues); err != nil {
		t.Fatalf("Cut: %v", err)
	}
	requireEqual(t, r.Repo.Git("-C", path, "symbolic-ref", "--short", "HEAD"), "feat")
	started := r.Host.Operations.Started()
	requireEqual(t, len(started), 1)
	outcome, finished := started[0].Result()
	requireEqual(t, finished && outcome.Succeeded, true)
	requireEqual(t, *started[0].Folder(), key)
}

func TestCutThroughTheWiredDepsFailsTheOperationWhenTheBranchExists(t *testing.T) {
	r := newRig(t)
	_, path := r.queue()
	r.Repo.Git("branch", "feat")
	_, err := branchout.New(r.deps()).Cut(r.call(), cutValues)
	var failure problem.Error
	if !errors.As(err, &failure) || failure.Kind != problem.KindFailed {
		t.Fatalf("err = %v, want a failed guest error", err)
	}
	outcome, finished := r.Host.Operations.Started()[0].Result()
	requireEqual(t, finished && !outcome.Succeeded, true)
	if got := r.Notices.ByThread[threadID]; !strings.Contains(got.Text, "feat") {
		t.Fatalf("notice = %+v", got)
	}
	requireEqual(t, strings.Contains(r.Repo.Git("worktree", "list"), path), false)
}

func requireEqual[T comparable](
	t *testing.T,
	got T,
	want T,
) {
	t.Helper()
	if got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
}

const (
	spaceID   = "space-1"
	threadID  = "thread-1"
	turnID    = "turn-1"
	cutValues = `{"branch":"feat"}`
)

type rig struct {
	T         *testing.T
	Repo      *fake.Repo
	Host      *fake.Host
	Notices   notices
	Locks     lock
	Listing   listing
	Refresher *refresher
	Log       *logger
	Ports     wire.Ports
}

func newRig(t *testing.T) (r *rig) {
	t.Helper()
	repo := fake.NewRepo(t)
	h := fake.NewHost(t.TempDir())
	git := gitRunner{runner: repo.Process()}
	lastTurn := domainturn.Info{ID: turnID}
	h.Threads.Seed(domainthread.Info{ID: threadID, SpaceID: spaceID, State: "idle", LastTurn: &lastTurn}, "")
	r = &rig{
		T:         t,
		Repo:      repo,
		Host:      h,
		Notices:   notices{ByThread: map[string]domainnotice.Notice{}},
		Locks:     lock{Refused: map[string]bool{}},
		Refresher: &refresher{},
		Log:       &logger{},
	}
	r.Ports = wire.Ports{
		Threads:    hostThreads{host: h},
		Notices:    r.Notices,
		Folders:    hostFolders{host: h},
		Allocator:  hostFolders{host: h},
		Git:        git,
		Worktrees:  worktree.New(worktreeRunner{git: git}, r.Log, func() []string { return []string{filepath.Dir(t.TempDir())} }, fake.OwnedWorktrees(), fake.DiskPaths{}),
		Operations: hostOperations{host: h},
		Names:      names{Name: "aaaa1111"},
		Locks:      r.Locks,
		Listing:    r.Listing,
		Refresher:  r.Refresher,
		Logger:     r.Log,
	}
	return r
}

func (r *rig) deps() branchout.Deps {
	r.Ports.Locks = r.Locks
	r.Ports.Listing = r.Listing
	return wire.NewDeps(r.Ports)
}

func (r *rig) repoKey() string {
	return owner.RepoKey(r.Repo.Dir())
}

func (r *rig) call() invocation.Call {
	return invocation.Call{SpaceID: spaceID, FolderKey: r.repoKey(), ThreadID: threadID, CWD: r.Repo.Dir()}
}

func (r *rig) queue() (
	key string,
	path string,
) {
	r.T.Helper()
	path = filepath.Join(r.T.TempDir(), "feat")
	key = owner.WorktreeKey(r.Repo.Dir(), path)
	lastTurn := domainturn.Info{ID: turnID}
	r.Host.Threads.Seed(domainthread.Info{ID: threadID, SpaceID: spaceID, State: "idle", LastTurn: &lastTurn, PendingMove: &key}, "")
	return key, path
}

type hostThreads struct {
	host *fake.Host
}

func (h hostThreads) Get(id string) (
	found state.Thread,
	err error,
) {
	info, err := h.host.Threads.Get(id)
	if err != nil {
		return state.Thread{}, err
	}
	found = state.Thread{ID: info.ID, SpaceID: info.SpaceID, PendingMove: info.PendingMove, MoveFailed: info.MoveFailed}
	if info.LastTurn != nil {
		found.LastTurn = &turn.Turn{ID: info.LastTurn.ID}
	}
	return found, nil
}

func (h hostThreads) Move(
	id string,
	folderKey string,
	prepare *string,
	prepareValues *string,
) error {
	return h.host.Threads.Move(id, folderKey, prepare, prepareValues)
}

type hostFolders struct {
	host *fake.Host
}

func (h hostFolders) List(space string) (
	folders []spec.Folder,
	err error,
) {
	listed, err := h.host.Folders.List(space)
	for _, entry := range listed {
		folders = append(folders, hostFolderOf(entry))
	}
	return folders, err
}

func (h hostFolders) Upsert(
	item spec.Spec,
	expectedRev *uint64,
) (
	stored spec.Folder,
	err error,
) {
	upserted, err := h.host.Folders.Upsert(fakeSpecOf(item), expectedRev)
	return hostFolderOf(upserted), err
}

func (h hostFolders) Relabel(
	space string,
	key string,
	label string,
) error {
	_, _, reviser := hostfolder.New(folder.Table(h.host.Folders), unobserved{})
	return reviser.Relabel(space, key, label)
}

type unobserved struct{}

func (unobserved) Written(spec.Folder) {}

func (h hostFolders) Remove(
	space string,
	key string,
) error {
	return h.host.Folders.Remove(space, key)
}

func (h hostFolders) AllocatePath(
	space string,
	hint string,
) (
	path string,
	err error,
) {
	return h.host.Folders.AllocatePath(space, hint)
}

func hostFolderOf(entry folder.Folder) spec.Folder {
	item := entry.Spec
	return spec.Folder{
		ID:  entry.ID,
		Rev: entry.Rev,
		Spec: spec.Spec{
			SpaceID: item.SpaceID,
			Key:     item.Key,
			Parent:  item.Parent,
			Path:    item.Path,
			Style: style.Style{
				Icon:      item.Style.Icon,
				Font:      style.Font(item.Style.Font),
				Label:     item.Style.Label,
				Subtext:   item.Style.Subtext,
				TitleFrom: style.TitleFrom(item.Style.TitleFrom),
				View:      item.Style.View,
			},
			State:     spec.State{Phase: spec.Phase(item.State.Phase), Detail: item.State.Detail},
			ForThread: item.ForThread,
		},
	}
}

func fakeSpecOf(item spec.Spec) folder.Spec {
	return folder.Spec{
		SpaceID: item.SpaceID,
		Key:     item.Key,
		Parent:  item.Parent,
		Path:    item.Path,
		Style: folder.Style{
			Icon:      item.Style.Icon,
			Font:      string(item.Style.Font),
			Label:     item.Style.Label,
			Subtext:   item.Style.Subtext,
			TitleFrom: string(item.Style.TitleFrom),
			View:      item.Style.View,
		},
		State:     folder.State{Phase: string(item.State.Phase), Detail: item.State.Detail},
		ForThread: item.ForThread,
	}
}

type hostOperations struct {
	host *fake.Host
}

func (h hostOperations) Start(
	kind string,
	label string,
	key *string,
	thread *string,
) (
	operation hostoperation.Operation,
	err error,
) {
	return hostoperation.New(h.imports()).Start(kind, label, key, thread)
}

func (h hostOperations) imports() hostoperation.Imports {
	return hostoperation.Imports{
		Release: handover.Free,
		Start: func(
			kind string,
			label string,
			key cm.Option[types.FolderKey],
			thread cm.Option[string],
		) cm.Result[witoperations.ErrorShape, witoperations.Operation, types.Error] {
			var folderKey *string
			if held := key.Some(); held != nil {
				text := string(*held)
				folderKey = &text
			}
			if _, err := h.host.Operations.Start(kind, label, folderKey, thread.Some()); err != nil {
				return cm.Err[cm.Result[witoperations.ErrorShape, witoperations.Operation, types.Error]](types.ErrorFailed(err.Error()))
			}
			return cm.OK[cm.Result[witoperations.ErrorShape, witoperations.Operation, types.Error]](witoperations.Operation(len(h.host.Operations.Started())))
		},
		ID: func(handle witoperations.Operation) string {
			return h.started(handle).ID()
		},
		Finish: func(
			handle witoperations.Operation,
			outcome witoperations.Outcome,
		) cm.Result[types.Error, struct{}, types.Error] {
			if err := h.started(handle).Finish(outcomeOf(outcome)); err != nil {
				return cm.Err[cm.Result[types.Error, struct{}, types.Error]](types.ErrorFailed(err.Error()))
			}
			return cm.OK[cm.Result[types.Error, struct{}, types.Error]](struct{}{})
		},
		Drop: func(witoperations.Operation) {},
	}
}

func (h hostOperations) started(handle witoperations.Operation) *domainoperation.Operation {
	return h.host.Operations.Started()[int(handle)-1]
}

func outcomeOf(outcome witoperations.Outcome) domainoperation.Outcome {
	if failed := outcome.Failed(); failed != nil {
		return domainoperation.Outcome{Text: *failed}
	}
	return domainoperation.Outcome{Succeeded: true}
}

type gitRunner struct {
	runner *process.Exec
}

func (g gitRunner) Run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	child, err := g.runner.Run(process.Command{Template: "git", Args: args, Cwd: dir})
	if err != nil {
		return cli.Result{}, err
	}
	stdout, stderr := child.Output()
	exit, err := child.Wait()
	return cli.Result{Stdout: string(stdout), Stderr: string(stderr), ExitCode: int(exit)}, err
}

type worktreeRunner struct {
	git gitRunner
}

func (r worktreeRunner) Run(req port.Request) (
	result port.Result,
	err error,
) {
	out, err := r.git.Run(req.Cwd, req.Args...)
	return port.Result{Stdout: out.Stdout, Stderr: out.Stderr, ExitCode: out.ExitCode}, err
}

type listing struct {
	Stored  []store.Entry
	Failure error
}

func (s listing) List(string) (
	folders []store.Entry,
	err error,
) {
	return s.Stored, s.Failure
}

type lock struct {
	Refused map[string]bool
	Failure error
}

func (c lock) Check(
	ownerKey string,
	operation scope.Operation,
) error {
	if c.Failure != nil {
		return c.Failure
	}
	if c.Refused[ownerKey] {
		return veto.RefusedError{Operation: operation, Reason: "locked"}
	}
	return nil
}

type logger struct {
	Warnings []string
}

func (l *logger) Warn(message string) {
	l.Warnings = append(l.Warnings, message)
}

type names struct{ Name string }

func (n names) Short() string {
	return n.Name
}

type notices struct {
	ByThread map[string]domainnotice.Notice
}

func (n notices) Set(
	thread string,
	notice domainnotice.Notice,
) error {
	n.ByThread[thread] = notice
	return nil
}

func (n notices) Replay(string) error {
	return nil
}

func (n notices) Get(thread string) (
	notice domainnotice.Notice,
	found bool,
	err error,
) {
	notice, found = n.ByThread[thread]
	return notice, found, nil
}

type refresher struct {
	Keys    []string
	Failure error
}

func (r *refresher) Refresh(
	_ string,
	stored ...store.Entry,
) error {
	for _, entry := range stored {
		r.Keys = append(r.Keys, entry.Spec.Key)
	}
	return r.Failure
}
