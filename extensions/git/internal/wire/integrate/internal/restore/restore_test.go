package restore_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	lifecycle "github.com/char2cs/crowbar/extensions/git/internal/integrate/lifecycle"
	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	veto "github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
	port "github.com/char2cs/crowbar/extensions/git/internal/worktree/port"

	"go.bytecodealliance.org/cm"

	witoperations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/operations"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/file"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	domainfolder "github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	domainoperation "github.com/char2cs/crowbar/extensions/git/internal/fake/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/process"
	domainowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	hostoperation "github.com/char2cs/crowbar/extensions/git/internal/host/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/merge"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/integrate"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

type scriptedGit struct {
	gitDir   cli.Result
	abort    cli.Result
	failure  error
	commands []string
}

func (g *scriptedGit) Run(
	_ string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	g.commands = append(g.commands, strings.Join(args, " "))
	if g.failure != nil {
		return cli.Result{}, g.failure
	}
	if args[0] == "rev-parse" {
		return g.gitDir, nil
	}
	return g.abort, nil
}

type markerFiles struct {
	present []string
}

func (f markerFiles) Stat(path string) (
	entry file.Entry,
	err error,
) {
	if slices.Contains(f.present, path) {
		return file.Entry{}, nil
	}
	return file.Entry{}, errors.New("missing")
}

func TestRestorerAbortsWhatWasLeftInProgress(t *testing.T) {
	cases := []struct {
		name    string
		gitDir  cli.Result
		present []string
		abort   cli.Result
		failure error
		want    []string
		wantErr bool
	}{
		{"nothing in progress", cli.Result{Stdout: ".git\n"}, nil, cli.Result{}, nil, []string{"rev-parse --git-dir"}, false},
		{"rebase", cli.Result{Stdout: ".git\n"}, []string{"/wt/.git/rebase-merge"}, cli.Result{}, nil, []string{"rev-parse --git-dir", "rebase --abort"}, false},
		{"applying rebase", cli.Result{Stdout: ".git\n"}, []string{"/wt/.git/rebase-apply"}, cli.Result{}, nil, []string{"rev-parse --git-dir", "rebase --abort"}, false},
		{"squash", cli.Result{Stdout: "/main/.git/worktrees/wt\n"}, []string{"/main/.git/worktrees/wt/SQUASH_HEAD"}, cli.Result{}, nil, []string{"rev-parse --git-dir", "reset --merge"}, false},
		{"merge", cli.Result{Stdout: ".git\n"}, []string{"/wt/.git/MERGE_HEAD"}, cli.Result{}, nil, []string{"rev-parse --git-dir", "merge --abort"}, false},
		{"squash message", cli.Result{Stdout: ".git\n"}, []string{"/wt/.git/SQUASH_MSG"}, cli.Result{}, nil, []string{"rev-parse --git-dir", "reset --merge"}, false},
		{"git dir unknown", cli.Result{ExitCode: 128}, []string{"/wt/.git/MERGE_HEAD"}, cli.Result{}, nil, []string{"rev-parse --git-dir", "merge --abort"}, false},
		{"abort refused", cli.Result{Stdout: ".git\n"}, []string{"/wt/.git/MERGE_HEAD"}, cli.Result{ExitCode: 1, Stderr: "no"}, nil, []string{"rev-parse --git-dir", "merge --abort"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			git := &scriptedGit{gitDir: tc.gitDir, abort: tc.abort, failure: tc.failure}
			deps := wire.NewDeps(wire.Ports{Git: git, Files: markerFiles{present: tc.present}})
			err := deps.Restorer.LeaveAsFound(filepath.Join("/wt"))
			requireEqual(t, err != nil, tc.wantErr)
			requireEqual(t, strings.Join(git.commands, ";"), strings.Join(tc.want, ";"))
		})
	}
}

func TestRestorerReportsAGitFailure(t *testing.T) {
	git := &scriptedGit{failure: errors.New("boom"), gitDir: cli.Result{}}
	deps := wire.NewDeps(wire.Ports{Git: git, Files: markerFiles{present: []string{"/wt/.git/MERGE_HEAD"}}})
	if err := deps.Restorer.LeaveAsFound("/wt"); err == nil {
		t.Fatal("LeaveAsFound ignored a git failure")
	}
}

func TestRestorerAbortsARealConflictedMerge(t *testing.T) {
	r := newRig(t)
	r.repo.Git("checkout", "-q", "-b", "other")
	r.repo.Write("a.txt", "other\n")
	r.repo.Git("commit", "-aqm", "other")
	r.repo.Git("checkout", "-q", mainBranch)
	r.repo.Write("a.txt", "main\n")
	r.repo.Git("commit", "-aqm", "main")
	if result, err := r.git.Run(r.repo.Dir(), "merge", "other"); err != nil || result.ExitCode == 0 {
		t.Fatalf("merge = %+v, %v, want a conflict", result, err)
	}
	if err := r.deps().Restorer.LeaveAsFound(r.repo.Dir()); err != nil {
		t.Fatalf("LeaveAsFound: %v", err)
	}
	requireEqual(t, r.repo.Git("status", "--porcelain"), "")
	if err := r.deps().Restorer.LeaveAsFound(r.repo.Dir()); err != nil {
		t.Fatalf("LeaveAsFound on a clean checkout: %v", err)
	}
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
		Lister:     worktree.New(worktreeRunner{git: git}, log, func() []string { return nil }),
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

const mainBranch = "main"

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
	stored store.Entry,
) error {
	r.keys = append(r.keys, stored.Spec.Key)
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
	entry file.Entry,
	err error,
) {
	_, err = os.Stat(path)
	return file.Entry{}, err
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

type storedFolders struct {
	stored  []store.Entry
	failure error
}

func (s storedFolders) List(string) (
	folders []store.Entry,
	err error,
) {
	return s.stored, s.failure
}

const spaceID = "space-1"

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
