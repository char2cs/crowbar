package thread_test

import (
	"path/filepath"
	"testing"

	witoperations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/operations"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout"
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	hostoperation "github.com/char2cs/crowbar/extensions/git/internal/host/operation"
	hostthread "github.com/char2cs/crowbar/extensions/git/internal/host/thread"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/branchout"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
	"go.bytecodealliance.org/cm"
)

type getCase struct {
	name string
	info fake.ThreadInfo
	want [3]string
}

func (tc getCase) run() func(t *testing.T) {
	return func(t *testing.T) {
		r := newRig(t)
		r.host.Threads.Seed(tc.info, "")
		got, err := r.deps().Threads.Get(tc.info.ID)
		if err != nil {
			t.Fatalf("Get: %v", err)
		}
		requireEqual(t, [3]string{got.LastTurn, got.PendingMove, got.MoveFailed}, tc.want)
	}
}

func TestThreadViewGetFlattensTheHostThread(t *testing.T) {
	pending, failed := "repo:/r/wt:/w", "boom"
	turn := fake.TurnInfo{ID: turnID}
	cases := []getCase{
		{"bare", fake.ThreadInfo{ID: "a", SpaceID: spaceID}, [3]string{}},
		{"turn", fake.ThreadInfo{ID: "b", SpaceID: spaceID, LastTurn: &turn}, [3]string{turnID, "", ""}},
		{"move and failure", fake.ThreadInfo{ID: "c", SpaceID: spaceID, PendingMove: &pending, MoveFailed: &failed}, [3]string{"", pending, failed}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run())
	}
}

func TestThreadViewGetReportsAMissingThread(t *testing.T) {
	if _, err := newRig(t).deps().Threads.Get("none"); err == nil {
		t.Fatal("Get of a missing thread succeeded")
	}
}

func TestThreadViewMoveCarriesThePreparedAction(t *testing.T) {
	r := newRig(t)
	if err := r.deps().Threads.Move(threadID, "folder-key", "git.action", cutValues); err != nil {
		t.Fatalf("Move: %v", err)
	}
	moves := r.host.Threads.Moves()
	requireEqual(t, len(moves), 1)
	requireEqual(t, [3]string{moves[0].Folder, *moves[0].Prepare, *moves[0].PrepareValues}, [3]string{"folder-key", "git.action", cutValues})
	if err := r.deps().Threads.Move("none", "folder-key", "a", "{}"); err == nil {
		t.Fatal("Move of a missing thread succeeded")
	}
}

func newRig(t *testing.T) (r *rig) {
	t.Helper()
	repo := fake.NewRepo(t)
	host := fake.NewHost(t.TempDir())
	git := execGit{exec: repo.Process()}
	turn := fake.TurnInfo{ID: turnID}
	host.Threads.Seed(fake.ThreadInfo{ID: threadID, SpaceID: spaceID, State: "idle", LastTurn: &turn}, "")
	r = &rig{
		t:         t,
		repo:      repo,
		host:      host,
		notices:   recordedNotices{byThread: map[string]branchout.Notice{}},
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

const turnID = "turn-1"

const spaceID = "space-1"

const threadID = "thread-1"

const cutValues = `{"branch":"feat"}`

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

func (r *rig) deps() branchout.Deps {
	r.ports.Locks = r.locks
	r.ports.Listing = r.listing
	return wire.NewDeps(r.ports)
}

func (r *rig) repoKey() string {
	return folder.RepoKey(r.repo.Dir())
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
	key = folder.WorktreeKey(r.repo.Dir(), path)
	turn := fake.TurnInfo{ID: turnID}
	r.host.Threads.Seed(fake.ThreadInfo{ID: threadID, SpaceID: spaceID, State: "idle", LastTurn: &turn, PendingMove: &key}, "")
	return key, path
}

type execGit struct {
	exec *fake.Exec
}

func (g execGit) Run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	child, err := g.exec.Run(fake.Command{Template: gitTemplate, Args: args, Cwd: dir})
	if err != nil {
		return cli.Result{}, err
	}
	stdout, stderr := child.Output()
	exit, err := child.Wait()
	return cli.Result{Stdout: string(stdout), Stderr: string(stderr), ExitCode: int(exit)}, err
}

type recordedNotices struct {
	byThread map[string]branchout.Notice
}

func (n recordedNotices) Set(
	thread string,
	notice branchout.Notice,
) error {
	n.byThread[thread] = notice
	return nil
}

func (n recordedNotices) Get(thread string) (
	notice branchout.Notice,
	found bool,
	err error,
) {
	notice, found = n.byThread[thread]
	return notice, found, nil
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

type refreshedFolders struct {
	keys    []string
	failure error
}

func (r *refreshedFolders) Refresh(
	_ string,
	stored folder.Stored,
) error {
	r.keys = append(r.keys, stored.Spec.Key)
	return r.failure
}

type silentLogger struct {
	warnings []string
}

func (l *silentLogger) Warn(message string) {
	l.warnings = append(l.warnings, message)
}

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

func (h hostOperations) started(handle witoperations.Operation) *fake.Operation {
	return h.host.Operations.Started()[int(handle)-1]
}

type fixedNames struct{}

func (fixedNames) Short() string {
	return "aaaa1111"
}

type storedFolders struct {
	stored  []folder.Stored
	failure error
}

func (s storedFolders) List(string) (
	folders []folder.Stored,
	err error,
) {
	return s.stored, s.failure
}

const gitTemplate = "git"

func hostFolderOf(entry fake.Folder) hostfolder.Folder {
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

func fakeSpecOf(spec hostfolder.Spec) fake.FolderSpec {
	return fake.FolderSpec{
		SpaceID: spec.SpaceID,
		Key:     spec.Key,
		Parent:  spec.Parent,
		Path:    spec.Path,
		Style: fake.Style{
			Icon:      spec.Style.Icon,
			Font:      string(spec.Style.Font),
			Label:     spec.Style.Label,
			Subtext:   spec.Style.Subtext,
			TitleFrom: string(spec.Style.TitleFrom),
			View:      spec.Style.View,
		},
		State:     fake.FolderState{Phase: string(spec.State.Phase), Detail: spec.State.Detail},
		ForThread: spec.ForThread,
	}
}

type startResult = cm.Result[witoperations.ErrorShape, witoperations.Operation, types.Error]

type unitResult = cm.Result[types.Error, struct{}, types.Error]

func outcomeOf(outcome witoperations.Outcome) fake.Outcome {
	if failed := outcome.Failed(); failed != nil {
		return fake.Outcome{Text: *failed}
	}
	return fake.Outcome{Succeeded: true}
}
