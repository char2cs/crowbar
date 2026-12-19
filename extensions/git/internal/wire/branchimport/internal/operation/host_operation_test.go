package operation_test

import (
	"testing"

	witoperations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/operations"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/branchimport"
	"github.com/char2cs/crowbar/extensions/git/internal/branchimport/work"
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	domainfolder "github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	domainoperation "github.com/char2cs/crowbar/extensions/git/internal/fake/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/process"
	domainthread "github.com/char2cs/crowbar/extensions/git/internal/fake/thread"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/pull"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	hostoperation "github.com/char2cs/crowbar/extensions/git/internal/host/operation"
	domainstate "github.com/char2cs/crowbar/extensions/git/internal/host/thread/state"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/action"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/site"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/branchimport"
	wiregit "github.com/char2cs/crowbar/extensions/git/internal/wire/git"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
	"go.bytecodealliance.org/cm"
)

type finishCase struct {
	name string
	run  func(operation work.Operation) error
	want domainoperation.Outcome
}

func (c finishCase) check(t *testing.T) {
	r := newRig(t)
	operation, err := r.deps.Operations.Start("git.worktree-add", "Creating", nil, nil)
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	operation.SaveState("{}")
	if err = c.run(operation); err != nil {
		t.Fatalf("finish: %v", err)
	}
	started := r.host.Operations.Started()[0]
	state, saved := started.SavedState()
	outcome, finished := started.Result()
	if !saved || state != "{}" {
		t.Fatalf("state = %q saved %v", state, saved)
	}
	if !finished || outcome != c.want {
		t.Fatalf("outcome = %+v finished %v, want %+v", outcome, finished, c.want)
	}
}

func TestHostOperationFinishesWithTheOutcome(t *testing.T) {
	cases := []finishCase{
		{name: "succeed", run: func(o work.Operation) error { return o.Succeed() }, want: domainoperation.Outcome{Succeeded: true}},
		{name: "fail", run: func(o work.Operation) error { return o.Fail("no space") }, want: domainoperation.Outcome{Text: "no space"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

func newRig(t *testing.T) (r *rig) {
	t.Helper()
	repo := fake.NewRepo(t)
	bare := t.TempDir()
	repo.Git("clone", "--quiet", "--bare", repo.Dir(), bare)
	repo.Git("remote", "add", "origin", bare)
	repo.Git("branch", remoteTip)
	repo.Git("push", "--quiet", "origin", remoteTip)
	repo.Git("fetch", "--quiet", "origin")
	repo.Git("branch", "-D", remoteTip)
	host := fake.NewHost(t.TempDir())
	runner := execRunner{exec: repo.Process()}
	log := &recorder{}
	service := worktree.New(wiregit.NewWorktree(runner), log, func() []string { return nil })
	folders := hostFolders{host: host}
	r = &rig{t: t, repo: repo, host: host, locks: &recordingLocks{}, log: log}
	r.deps = wire.NewDeps(wire.Ports{
		Listing:    folders,
		Upserts:    folders,
		Allocator:  folders,
		Threads:    hostThreads{host: host},
		Operations: operationPort(host),
		Checkouts:  service,
		Holders:    service,
		Detacher:   service,
		Remotes:    service,
		Forge:      stubForge{},
		Locks:      r.locks,
		Actions:    memoryActions{states: map[string][]action.State{}},
		Git:        wiregit.NewGit(runner),
		Logger:     log,
	})
	r.service = branchimport.New(r.deps)
	if _, err := folders.Upsert(spaceID, record.Spec{Key: owner.RepoKey(repo.Dir())}, 0); err != nil {
		t.Fatalf("seed repo: %v", err)
	}
	return r
}

type rig struct {
	t       *testing.T
	repo    *fake.Repo
	host    *fake.Host
	locks   *recordingLocks
	log     *recorder
	service *branchimport.Service
	deps    branchimport.Deps
}

func (r *rig) call() invocation.Call {
	return invocation.Call{SpaceID: spaceID, FolderKey: owner.RepoKey(r.repo.Dir()), PendingThreadID: pendingID}
}

const remoteTip = "feat"

type execRunner struct {
	exec *process.Exec
}

func (r execRunner) Run(req cli.Request) (
	result cli.Result,
	err error,
) {
	child, err := r.exec.Run(process.Command{Template: "git", Args: req.Args, Cwd: req.Cwd})
	if err != nil {
		return cli.Result{}, err
	}
	stdout, stderr := child.Output()
	exit, err := child.Wait()
	return cli.Result{Stdout: string(stdout), Stderr: string(stderr), ExitCode: int(exit)}, err
}

type recorder struct {
	messages []string
}

func (r *recorder) Warn(message string) {
	r.messages = append(r.messages, message)
}

type hostFolders struct {
	host *fake.Host
}

func (f hostFolders) List(space string) (
	stored []store.Stored,
	err error,
) {
	listed, err := f.host.Folders.List(space)
	for _, entry := range listed {
		stored = append(stored, store.Stored{ID: entry.ID, Rev: entry.Rev, Spec: folderSpec(entry.Spec)})
	}
	return stored, err
}

func (f hostFolders) Upsert(
	space string,
	spec record.Spec,
	rev uint64,
) (
	stored store.Stored,
	err error,
) {
	upserted, err := f.host.Folders.Upsert(fakeSpec(space, spec), &rev)
	if err != nil {
		return store.Stored{}, err
	}
	return store.Stored{ID: upserted.ID, Rev: upserted.Rev, Spec: spec}, nil
}

func (f hostFolders) AllocatePath(
	space string,
	hint string,
) (
	path string,
	err error,
) {
	return f.host.Folders.AllocatePath(space, hint)
}

type recordingLocks struct {
	locked []site.Folder
}

func (l *recordingLocks) Lock(folder site.Folder) error {
	l.locked = append(l.locked, folder)
	return nil
}

type hostThreads struct {
	host *fake.Host
}

func (h hostThreads) Create(spec domainstate.Spec) (
	id string,
	err error,
) {
	return h.host.Threads.Create(domainthread.ThreadSpec{SpaceID: spec.SpaceID, Folder: spec.Folder})
}

func operationPort(host *fake.Host) *hostoperation.Port {
	return hostoperation.New(hostoperation.Imports{
		Start: func(
			kind string,
			label string,
			scope cm.Option[types.FolderKey],
			thread cm.Option[string],
		) startResult {
			var key *string
			if held := scope.Some(); held != nil {
				text := string(*held)
				key = &text
			}
			if _, err := host.Operations.Start(kind, label, key, thread.Some()); err != nil {
				return cm.Err[startResult](types.ErrorFailed(err.Error()))
			}
			return cm.OK[startResult](witoperations.Operation(len(host.Operations.Started())))
		},
		ID: func(handle witoperations.Operation) string {
			return host.Operations.Started()[int(handle)-1].ID()
		},
		SaveState: func(
			handle witoperations.Operation,
			state types.JSON,
		) {
			host.Operations.Started()[int(handle)-1].SaveState(string(state))
		},
		Finish: func(
			handle witoperations.Operation,
			outcome witoperations.Outcome,
		) unitResult {
			finished := domainoperation.Outcome{Succeeded: outcome.Failed() == nil}
			if failed := outcome.Failed(); failed != nil {
				finished.Text = *failed
			}
			if err := host.Operations.Started()[int(handle)-1].Finish(finished); err != nil {
				return cm.Err[unitResult](types.ErrorFailed(err.Error()))
			}
			return cm.OK[unitResult](struct{}{})
		},
		Drop: func(witoperations.Operation) {},
	})
}

type stubForge struct {
	protected []string
	links     []pull.PRLink
}

func (f stubForge) ProtectedBranches(string) []string {
	return f.protected
}

func (f stubForge) OpenPullRequests(string) []pull.PRLink {
	return f.links
}

type memoryActions struct {
	states map[string][]action.State
}

func (a memoryActions) Get(folder string) []action.State {
	return a.states[folder]
}

func (a memoryActions) Set(
	folder string,
	items []action.State,
) error {
	a.states[folder] = items
	return nil
}

const spaceID = "space-1"

const pendingID = "thread-pending"

func folderSpec(spec domainfolder.FolderSpec) record.Spec {
	return record.Spec{
		Key:    spec.Key,
		Parent: spec.Parent,
		Path:   spec.Path,
		Style: record.Style{
			Icon:      spec.Style.Icon,
			Font:      record.Font(spec.Style.Font),
			Label:     spec.Style.Label,
			Subtext:   spec.Style.Subtext,
			TitleFrom: record.TitleFrom(spec.Style.TitleFrom),
			View:      spec.Style.View,
		},
		State:     record.State{Phase: record.Phase(spec.State.Phase), Detail: spec.State.Detail},
		ForThread: spec.ForThread,
	}
}

func fakeSpec(
	space string,
	spec record.Spec,
) domainfolder.FolderSpec {
	return domainfolder.FolderSpec{
		SpaceID: space,
		Key:     spec.Key,
		Parent:  spec.Parent,
		Path:    spec.Path,
		Style: domainfolder.Style{
			Icon:      spec.Style.Icon,
			Font:      string(spec.Style.Font),
			Label:     spec.Style.Label,
			Subtext:   spec.Style.Subtext,
			TitleFrom: string(spec.Style.TitleFrom),
			View:      spec.Style.View,
		},
		State:     domainfolder.FolderState{Phase: string(spec.State.Phase), Detail: spec.State.Detail},
		ForThread: spec.ForThread,
	}
}

type startResult = cm.Result[witoperations.ErrorShape, witoperations.Operation, types.Error]

type unitResult = cm.Result[types.Error, struct{}, types.Error]
