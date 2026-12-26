package row_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	lifecycle "github.com/char2cs/crowbar/extensions/git/internal/integrate/lifecycle"
	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	veto "github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
	port "github.com/char2cs/crowbar/extensions/git/internal/worktree/port"

	"go.bytecodealliance.org/cm"

	witoperations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/operations"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	cliport "github.com/char2cs/crowbar/extensions/git/internal/cli/port"
	domainowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	hostoperation "github.com/char2cs/crowbar/extensions/git/internal/host/operation"
	domainkind "github.com/char2cs/crowbar/extensions/git/internal/integrate/kind"
	"github.com/char2cs/crowbar/extensions/git/internal/merge"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/integrate"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	domainfolder "github.com/char2cs/crowbar/extensions/git/tests/fake/folder"
	domainoperation "github.com/char2cs/crowbar/extensions/git/tests/fake/operation"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/process"
)

func TestFolderViewListDescribesEveryFolder(t *testing.T) {
	r := newRig(t)
	r.setup()
	key, path := r.branch("feat", r.repoKey())
	placeholder := domainowner.BranchKey(r.repo.Dir(), "held")
	r.seed(placeholder, r.repoKey(), "")
	r.seed("user:1", key, "/somewhere")
	placed := domainowner.BranchKey(r.repo.Dir(), "moved")
	own := filepath.Join(t.TempDir(), "moved")
	r.repo.Git("worktree", "add", own, "-b", "moved")
	r.seed(placed, r.repoKey(), own)
	busy, _ := r.host.Folders.Find(spaceID, key)
	busy.Spec.State = domainfolder.State{Phase: domainfolder.PhaseBusy}
	if _, err := r.host.Folders.Upsert(busy.Spec, nil); err != nil {
		t.Fatalf("busy: %v", err)
	}
	r.locks.refused[placeholder] = true
	listed, err := r.deps().Folders.List(spaceID)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	byKey := map[string]domainkind.Folder{}
	for _, entry := range listed {
		byKey[entry.Key] = entry
	}
	want := map[string]domainkind.Folder{
		r.repoKey(): {Key: r.repoKey(), Kind: domainkind.Repo, Root: r.repo.Dir(), Path: r.repo.Dir(), Branch: mainBranch},
		key:         {Key: key, Parent: r.repoKey(), Kind: domainkind.Worktree, Root: r.repo.Dir(), Path: path, Branch: "feat", Busy: true},
		placeholder: {Key: placeholder, Parent: r.repoKey(), Kind: domainkind.Placeholder, Root: r.repo.Dir(), Branch: "held", Locked: true},
		"user:1":    {Key: "user:1", Parent: key, Kind: domainkind.User, Path: "/somewhere"},
		placed:      {Key: placed, Parent: r.repoKey(), Kind: domainkind.Worktree, Root: r.repo.Dir(), Path: own, Branch: "moved"},
	}
	requireEqual(t, len(byKey), len(want))
	for name, expected := range want {
		requireEqual(t, byKey[name], expected)
	}
}

type failureCase struct {
	name  string
	setup func(r *rig)
}

func (tc failureCase) run(t *testing.T) {
	r := newRig(t)
	tc.setup(r)
	if _, err := r.deps().Folders.List(spaceID); err == nil {
		t.Fatal("List ignored the failure")
	}
}

func TestFolderViewListReportsFailures(t *testing.T) {
	cases := []failureCase{
		{"host failure", func(r *rig) {
			r.setup()
			r.host.Faults.Inject(fault.CallFoldersList, fault.NewError(fault.KindFailed, "boom"), 1)
		}},
		{"lock check failure", func(r *rig) {
			r.setup()
			r.locks.failure = errors.New("boom")
		}},
		{"worktrees that cannot be listed", func(r *rig) {
			r.seed(domainowner.RepoKey("/missing"), "", "/missing")
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestFolderViewSetStateAndMoveWriteTheHostFolder(t *testing.T) {
	r := newRig(t)
	r.setup()
	key, _ := r.branch("feat", "")
	folders := r.deps().Folders
	if err := folders.SetState(spaceID, key, domainkind.State{Phase: domainkind.PhaseBusy, Detail: "Merging"}); err != nil {
		t.Fatalf("SetState: %v", err)
	}
	if err := folders.Move(spaceID, key, r.repoKey()); err != nil {
		t.Fatalf("Move: %v", err)
	}
	stored, _ := r.host.Folders.Find(spaceID, key)
	requireEqual(t, [3]string{stored.Spec.State.Phase, stored.Spec.State.Detail, *stored.Spec.Parent}, [3]string{"busy", "Merging", r.repoKey()})
	if err := folders.Move(spaceID, "missing", r.repoKey()); err == nil {
		t.Fatal("Move of a missing folder succeeded")
	}
}

func newRig(t *testing.T) (r *rig) {
	t.Helper()
	repo := fake.NewRepo(t)
	host := fake.NewHost(t.TempDir())
	git := execGit{exec: repo.Process()}
	log := &warnings{}
	r = &rig{
		t:         t,
		repo:      repo,
		host:      host,
		git:       git,
		locks:     lockChecker{refused: map[string]bool{}},
		threads:   idleThreads{running: map[string]bool{}},
		refresher: &refreshedFolders{},
		log:       log,
	}
	r.ports = wire.Ports{
		Folders:    hostFolders{host: host},
		Lister:     worktree.New(worktreeRunner{git: git}, log, func() []string { return nil }, fake.OwnedWorktrees(), fake.DiskPaths{}),
		Operations: hostOperations{host: host},
		Merging:    merge.New(git, diskFiles{}, log),
		Git:        git,
		Files:      diskFiles{},
		Strategies: fixedStrategy{},
		Refresher:  r.refresher,
		Logger:     log,
	}
	return r
}

const spaceID = "space-1"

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

type rig struct {
	t         *testing.T
	repo      *fake.Repo
	host      *fake.Host
	git       execGit
	locks     lockChecker
	threads   idleThreads
	listing   storedFolders
	refresher *refreshedFolders
	log       *warnings
	ports     wire.Ports
}

func (r *rig) deps() lifecycle.Deps {
	r.ports.Locks = r.locks
	r.ports.Threads = r.threads
	r.ports.Listing = r.listing
	return wire.NewDeps(r.ports)
}

func (r *rig) repoKey() string {
	return domainowner.RepoKey(r.repo.Dir())
}

func (r *rig) seed(
	key string,
	parent string,
	path string,
) {
	r.t.Helper()
	item := domainfolder.Spec{SpaceID: spaceID, Key: key, Path: &path, State: domainfolder.State{Phase: domainfolder.PhaseReady}}
	if parent != "" {
		item.Parent = &parent
	}
	if _, err := r.host.Folders.Upsert(item, nil); err != nil {
		r.t.Fatalf("seed %s: %v", key, err)
	}
}

func (r *rig) branch(
	name string,
	parent string,
) (
	key string,
	path string,
) {
	r.t.Helper()
	path = filepath.Join(r.t.TempDir(), name)
	r.repo.Git("worktree", "add", path, "-b", name)
	r.repo.Git("-C", path, "commit", "--allow-empty", "-m", name)
	key = domainowner.WorktreeKey(r.repo.Dir(), path)
	r.seed(key, parent, path)
	return key, path
}

func (r *rig) setup() {
	r.t.Helper()
	r.seed(r.repoKey(), "", r.repo.Dir())
}

const mainBranch = "main"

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

type warnings struct {
	messages []string
}

func (w *warnings) Warn(message string) {
	w.messages = append(w.messages, message)
}

type lockChecker struct {
	refused map[string]bool
	failure error
}

func (c lockChecker) Check(
	owner string,
	operation scope.Operation,
) error {
	if c.failure != nil {
		return c.failure
	}
	if c.refused[owner] {
		return veto.RefusedError{Operation: operation, Reason: "locked"}
	}
	return nil
}

type idleThreads struct {
	running map[string]bool
}

func (t idleThreads) Running(key string) (
	running bool,
	err error,
) {
	return t.running[key], nil
}

type refreshedFolders struct {
	keys    []string
	failure error
}

func (r *refreshedFolders) Refresh(
	_ string,
	stored ...store.Entry,
) error {
	for _, entry := range stored {
		r.keys = append(r.keys, entry.Spec.Key)
	}
	return r.failure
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

func (h hostFolders) SetState(
	space string,
	key string,
	state spec.State,
) error {
	found, ok := h.host.Folders.Find(space, key)
	if !ok {
		return fault.NewError(fault.KindNotFound, key)
	}
	found.Spec.State = domainfolder.State{Phase: string(state.Phase), Detail: state.Detail}
	_, err := h.host.Folders.Upsert(found.Spec, &found.Rev)
	return err
}

func (h hostFolders) Move(
	space string,
	key string,
	parent string,
) error {
	found, ok := h.host.Folders.Find(space, key)
	if !ok {
		return fault.NewError(fault.KindNotFound, key)
	}
	found.Spec.Parent = &parent
	_, err := h.host.Folders.Upsert(found.Spec, &found.Rev)
	return err
}

type worktreeRunner struct {
	git execGit
}

func (r worktreeRunner) Run(req port.Request) (
	result port.Result,
	err error,
) {
	out, err := r.git.Run(req.Cwd, req.Args...)
	return port.Result{Stdout: out.Stdout, Stderr: out.Stderr, ExitCode: out.ExitCode}, err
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
		SaveState: func(
			handle witoperations.Operation,
			state types.JSON,
		) {
			h.started(handle).SaveState(string(state))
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

func (h hostOperations) started(handle witoperations.Operation) *domainoperation.Operation {
	return h.host.Operations.Started()[int(handle)-1]
}

type diskFiles struct{}

func (diskFiles) Stat(path string) (
	entry cliport.Entry,
	err error,
) {
	_, err = os.Stat(path)
	return cliport.Entry{}, err
}

func (diskFiles) Read(
	path string,
	_ uint64,
	_ uint32,
) (
	data []byte,
	err error,
) {
	return os.ReadFile(path)
}

type fixedStrategy struct{}

func (fixedStrategy) Strategy(string) (
	strategy scope.Strategy,
	err error,
) {
	return scope.StrategyMerge, nil
}

func (fixedStrategy) SetStrategy(
	string,
	scope.Strategy,
) error {
	return nil
}

const gitTemplate = "git"

func hostFolderOf(entry domainfolder.Folder) spec.Folder {
	item := entry.Spec
	return spec.Folder{
		ID:  entry.ID,
		Rev: entry.Rev,
		Spec: spec.Spec{
			SpaceID: item.SpaceID,
			Key:     item.Key,
			Parent:  item.Parent,
			Path:    item.Path,
			State:   spec.State{Phase: spec.Phase(item.State.Phase), Detail: item.State.Detail},
		},
	}
}

type startResult = cm.Result[witoperations.ErrorShape, witoperations.Operation, types.Error]

type unitResult = cm.Result[types.Error, struct{}, types.Error]

func outcomeOf(outcome witoperations.Outcome) domainoperation.Outcome {
	if failed := outcome.Failed(); failed != nil {
		return domainoperation.Outcome{Text: *failed}
	}
	if note := outcome.Succeeded().Some(); note != nil {
		return domainoperation.Outcome{Succeeded: true, Text: *note}
	}
	return domainoperation.Outcome{Succeeded: true}
}

func (fed execGit) Feed(
	dir string,
	_ []byte,
	args ...string,
) (
	cli.Result,
	error,
) {
	return fed.Run(dir, args...)
}
