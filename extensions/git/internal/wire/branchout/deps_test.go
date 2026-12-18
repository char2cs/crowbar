package branchout_test

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"go.bytecodealliance.org/cm"

	witoperations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/operations"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/notice"
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/process"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/thread"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/turn"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	hostoperation "github.com/char2cs/crowbar/extensions/git/internal/host/operation"
	hostthread "github.com/char2cs/crowbar/extensions/git/internal/host/thread"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/branchout"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

const (
	spaceID     = "space-1"
	threadID    = "thread-1"
	turnID      = "turn-1"
	cutValues   = `{"branch":"feat"}`
	gitTemplate = "git"
)

type (
	startResult = cm.Result[witoperations.ErrorShape, witoperations.Operation, types.Error]
	unitResult  = cm.Result[types.Error, struct{}, types.Error]
)

type hostThreads struct {
	host *fake.Host
}

func (h hostThreads) Get(id string) (
	found hostthread.Thread,
	err error,
) {
	info, err := h.host.Threads.Get(id)
	if err != nil {
		return hostthread.Thread{}, err
	}
	found = hostthread.Thread{ID: info.ID, SpaceID: info.SpaceID, PendingMove: info.PendingMove, MoveFailed: info.MoveFailed}
	if info.LastTurn != nil {
		found.LastTurn = &hostthread.Turn{ID: info.LastTurn.ID}
	}
	return found, nil
}

func (h hostThreads) Move(
	id string,
	folder string,
	prepare *string,
	prepareValues *string,
) error {
	return h.host.Threads.Move(id, folder, prepare, prepareValues)
}

type hostFolders struct {
	host *fake.Host
}

func (h hostFolders) List(space string) (
	folders []hostfolder.Folder,
	err error,
) {
	listed, err := h.host.Folders.List(space)
	for _, entry := range listed {
		folders = append(folders, hostFolderOf(entry))
	}
	return folders, err
}

func (h hostFolders) Upsert(
	spec hostfolder.Spec,
	expectedRev *uint64,
) (
	stored hostfolder.Folder,
	err error,
) {
	upserted, err := h.host.Folders.Upsert(fakeSpecOf(spec), expectedRev)
	return hostFolderOf(upserted), err
}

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

func hostFolderOf(entry folder.Folder) hostfolder.Folder {
	spec := entry.Spec
	return hostfolder.Folder{
		ID:  entry.ID,
		Rev: entry.Rev,
		Spec: hostfolder.Spec{
			SpaceID: spec.SpaceID,
			Key:     spec.Key,
			Parent:  spec.Parent,
			Path:    spec.Path,
			Style: hostfolder.Style{
				Icon:      spec.Style.Icon,
				Font:      hostfolder.Font(spec.Style.Font),
				Label:     spec.Style.Label,
				Subtext:   spec.Style.Subtext,
				TitleFrom: hostfolder.TitleFrom(spec.Style.TitleFrom),
				View:      spec.Style.View,
			},
			State:     hostfolder.State{Phase: hostfolder.Phase(spec.State.Phase), Detail: spec.State.Detail},
			ForThread: spec.ForThread,
		},
	}
}

func fakeSpecOf(spec hostfolder.Spec) folder.FolderSpec {
	return folder.FolderSpec{
		SpaceID: spec.SpaceID,
		Key:     spec.Key,
		Parent:  spec.Parent,
		Path:    spec.Path,
		Style: folder.Style{
			Icon:      spec.Style.Icon,
			Font:      string(spec.Style.Font),
			Label:     spec.Style.Label,
			Subtext:   spec.Style.Subtext,
			TitleFrom: string(spec.Style.TitleFrom),
			View:      spec.Style.View,
		},
		State:     folder.FolderState{Phase: string(spec.State.Phase), Detail: spec.State.Detail},
		ForThread: spec.ForThread,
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
	operation *hostoperation.Operation,
	err error,
) {
	return hostoperation.New(h.imports()).Start(kind, label, key, thread)
}

func (h hostOperations) imports() hostoperation.Imports {
	return hostoperation.Imports{
		Start: func(
			kind string,
			label string,
			key cm.Option[types.FolderKey],
			thread cm.Option[string],
		) startResult {
			var folderKey *string
			if held := key.Some(); held != nil {
				text := string(*held)
				folderKey = &text
			}
			if _, err := h.host.Operations.Start(kind, label, folderKey, thread.Some()); err != nil {
				return cm.Err[startResult](types.ErrorFailed(err.Error()))
			}
			return cm.OK[startResult](witoperations.Operation(len(h.host.Operations.Started())))
		},
		ID: func(handle witoperations.Operation) string {
			return h.started(handle).ID()
		},
		Finish: func(
			handle witoperations.Operation,
			outcome witoperations.Outcome,
		) unitResult {
			if err := h.started(handle).Finish(outcomeOf(outcome)); err != nil {
				return cm.Err[unitResult](types.ErrorFailed(err.Error()))
			}
			return cm.OK[unitResult](struct{}{})
		},
		Drop: func(witoperations.Operation) {},
	}
}

func (h hostOperations) started(handle witoperations.Operation) *operation.Operation {
	return h.host.Operations.Started()[int(handle)-1]
}

func outcomeOf(outcome witoperations.Outcome) operation.Outcome {
	if failed := outcome.Failed(); failed != nil {
		return operation.Outcome{Text: *failed}
	}
	return operation.Outcome{Succeeded: true}
}

type execGit struct {
	exec *process.Exec
}

func (g execGit) Run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	child, err := g.exec.Run(process.Command{Template: gitTemplate, Args: args, Cwd: dir})
	if err != nil {
		return cli.Result{}, err
	}
	stdout, stderr := child.Output()
	exit, err := child.Wait()
	return cli.Result{Stdout: string(stdout), Stderr: string(stderr), ExitCode: int(exit)}, err
}

type worktreeRunner struct {
	git execGit
}

func (r worktreeRunner) Run(req worktree.Request) (
	result worktree.Result,
	err error,
) {
	out, err := r.git.Run(req.Cwd, req.Args...)
	return worktree.Result{Stdout: out.Stdout, Stderr: out.Stderr, ExitCode: out.ExitCode}, err
}

type silentLogger struct {
	warnings []string
}

func (l *silentLogger) Warn(message string) {
	l.warnings = append(l.warnings, message)
}

type recordedNotices struct {
	byThread map[string]notice.Notice
}

func (n recordedNotices) Set(
	thread string,
	notice notice.Notice,
) error {
	n.byThread[thread] = notice
	return nil
}

func (n recordedNotices) Get(thread string) (
	notice notice.Notice,
	found bool,
	err error,
) {
	notice, found = n.byThread[thread]
	return notice, found, nil
}

type fixedNames struct{}

func (fixedNames) Short() string {
	return "aaaa1111"
}

type lockChecker struct {
	refused map[string]bool
	failure error
}

func (c lockChecker) Check(
	owner string,
	operation lock.Operation,
) error {
	if c.failure != nil {
		return c.failure
	}
	if c.refused[owner] {
		return lock.RefusedError{Operation: operation, Reason: "locked"}
	}
	return nil
}

type storedFolders struct {
	stored  []store.Stored
	failure error
}

func (s storedFolders) List(string) (
	folders []store.Stored,
	err error,
) {
	return s.stored, s.failure
}

type refreshedFolders struct {
	keys    []string
	failure error
}

func (r *refreshedFolders) Refresh(
	_ string,
	stored store.Stored,
) error {
	r.keys = append(r.keys, stored.Spec.Key)
	return r.failure
}

type rig struct {
	t         *testing.T
	repo      *fake.Repo
	host      *fake.Host
	notices   recordedNotices
	locks     lockChecker
	listing   storedFolders
	refresher *refreshedFolders
	log       *silentLogger
	ports     wire.Ports
}

func newRig(t *testing.T) (r *rig) {
	t.Helper()
	repo := fake.NewRepo(t)
	host := fake.NewHost(t.TempDir())
	git := execGit{exec: repo.Process()}
	turn := turn.TurnInfo{ID: turnID}
	host.Threads.Seed(thread.ThreadInfo{ID: threadID, SpaceID: spaceID, State: "idle", LastTurn: &turn}, "")
	r = &rig{
		t:         t,
		repo:      repo,
		host:      host,
		notices:   recordedNotices{byThread: map[string]notice.Notice{}},
		locks:     lockChecker{refused: map[string]bool{}},
		refresher: &refreshedFolders{},
		log:       &silentLogger{},
	}
	r.ports = wire.Ports{
		Threads:    hostThreads{host: host},
		Notices:    r.notices,
		Folders:    hostFolders{host: host},
		Allocator:  hostFolders{host: host},
		Git:        git,
		Worktrees:  worktree.New(worktreeRunner{git: git}, r.log, func() []string { return []string{filepath.Dir(t.TempDir())} }),
		Operations: hostOperations{host: host},
		Names:      fixedNames{},
		Locks:      r.locks,
		Listing:    r.listing,
		Refresher:  r.refresher,
		Logger:     r.log,
	}
	return r
}

func (r *rig) deps() branchout.Deps {
	r.ports.Locks = r.locks
	r.ports.Listing = r.listing
	return wire.NewDeps(r.ports)
}

func (r *rig) repoKey() string {
	return owner.RepoKey(r.repo.Dir())
}

func (r *rig) call() guest.Call {
	return guest.Call{SpaceID: spaceID, FolderKey: r.repoKey(), ThreadID: threadID, CWD: r.repo.Dir()}
}

func (r *rig) queue() (
	key string,
	path string,
) {
	r.t.Helper()
	path = filepath.Join(r.t.TempDir(), "feat")
	key = owner.WorktreeKey(r.repo.Dir(), path)
	turn := turn.TurnInfo{ID: turnID}
	r.host.Threads.Seed(thread.ThreadInfo{ID: threadID, SpaceID: spaceID, State: "idle", LastTurn: &turn, PendingMove: &key}, "")
	return key, path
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

func TestCutThroughTheWiredDepsMakesTheBranchInANewWorktree(t *testing.T) {
	r := newRig(t)
	key, path := r.queue()
	if _, err := branchout.New(r.deps()).Cut(r.call(), cutValues); err != nil {
		t.Fatalf("Cut: %v", err)
	}
	requireEqual(t, r.repo.Git("-C", path, "symbolic-ref", "--short", "HEAD"), "feat")
	started := r.host.Operations.Started()
	requireEqual(t, len(started), 1)
	outcome, finished := started[0].Result()
	requireEqual(t, finished && outcome.Succeeded, true)
	requireEqual(t, *started[0].Folder(), key)
}

func TestCutThroughTheWiredDepsFailsTheOperationWhenTheBranchExists(t *testing.T) {
	r := newRig(t)
	_, path := r.queue()
	r.repo.Git("branch", "feat")
	_, err := branchout.New(r.deps()).Cut(r.call(), cutValues)
	var failure guest.Error
	if !errors.As(err, &failure) || failure.Kind != guest.KindFailed {
		t.Fatalf("err = %v, want a failed guest error", err)
	}
	outcome, finished := r.host.Operations.Started()[0].Result()
	requireEqual(t, finished && !outcome.Succeeded, true)
	if got := r.notices.byThread[threadID]; !strings.Contains(got.Text, "feat") {
		t.Fatalf("notice = %+v", got)
	}
	requireEqual(t, strings.Contains(r.repo.Git("worktree", "list"), path), false)
}
