package provision_test

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	intake "github.com/char2cs/crowbar/extensions/git/internal/provision/intake"

	"go.bytecodealliance.org/cm"

	witoperations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/operations"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	hostoperation "github.com/char2cs/crowbar/extensions/git/internal/host/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/provision"
	wiregit "github.com/char2cs/crowbar/extensions/git/internal/wire"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/provision"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/folder"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/operation"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/process"
)

const (
	newThreadAction = "git.new-thread"
	spaceID         = "space-1"
	threadID        = "thread-1"
	featName        = "feat/x"
	mainName        = "main"
)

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

type hostFolders struct {
	host *fake.Host
}

func (f hostFolders) List(space string) (
	stored []store.Entry,
	err error,
) {
	listed, err := f.host.Folders.List(space)
	for _, entry := range listed {
		stored = append(stored, store.Entry{ID: entry.ID, Rev: entry.Rev, Spec: folderSpec(entry.Spec)})
	}
	return stored, err
}

func (f hostFolders) Upsert(
	space string,
	spec record.Spec,
	rev uint64,
) (
	stored store.Entry,
	err error,
) {
	upserted, err := f.host.Folders.Upsert(fakeSpec(space, spec), &rev)
	if err != nil {
		return store.Entry{}, err
	}
	return store.Entry{ID: upserted.ID, Rev: upserted.Rev, Spec: spec}, nil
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

func folderSpec(spec folder.Spec) record.Spec {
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
) folder.Spec {
	return folder.Spec{
		SpaceID: space,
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
		State:     folder.State{Phase: string(spec.State.Phase), Detail: spec.State.Detail},
		ForThread: spec.ForThread,
	}
}

type (
	startResult = cm.Result[witoperations.ErrorShape, witoperations.Operation, types.Error]
	unitResult  = cm.Result[types.Error, struct{}, types.Error]
)

func operationPort(host *fake.Host) hostoperation.Port {
	return hostoperation.New(hostoperation.Imports{
		Release: handover.Free,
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
			finished := operation.Outcome{Succeeded: outcome.Failed() == nil}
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

type recordingImporter struct {
	requests []intake.ImportRequest
}

func (i *recordingImporter) Import(
	_ invocation.Call,
	request intake.ImportRequest,
) (
	key string,
	err error,
) {
	i.requests = append(i.requests, request)
	return "imported", nil
}

type sequenceNames struct {
	queue []string
}

func (n *sequenceNames) Short() string {
	next := n.queue[0]
	n.queue = n.queue[1:]
	return next
}

type recorder struct {
	messages []string
}

func (r *recorder) Warn(message string) {
	r.messages = append(r.messages, message)
}

type rig struct {
	t        *testing.T
	repo     *fake.Repo
	host     *fake.Host
	importer *recordingImporter
	service  provision.Service
}

func newRig(t *testing.T) (r *rig) {
	t.Helper()
	repo := fake.NewRepo(t)
	host := fake.NewHost(t.TempDir())
	runner := execRunner{exec: repo.Process()}
	log := &recorder{}
	service := worktree.New(wiregit.NewWorktree(runner), log, func() []string { return nil }, fake.OwnedWorktrees(), fake.DiskPaths{})
	folders := hostFolders{host: host}
	r = &rig{t: t, repo: repo, host: host, importer: &recordingImporter{}}
	r.service = provision.New(wire.NewDeps(wire.Ports{
		Allocator:    folders,
		Git:          wiregit.NewGit(runner),
		Importer:     r.importer,
		Listing:      folders,
		Upserts:      folders,
		Checkouts:    service,
		ParentStarts: service,
		Operations:   operationPort(host),
		Names:        &sequenceNames{queue: []string{"aaaa1111", "bbbb2222"}},
		Logger:       log,
	}))
	return r
}

func (r *rig) repoKey() string {
	return owner.RepoKey(r.repo.Dir())
}

func (r *rig) call() invocation.Call {
	return invocation.Call{SpaceID: spaceID, FolderKey: r.repoKey(), PendingThreadID: threadID}
}

func (r *rig) createdFolder(result answer.ActionResult) folder.Folder {
	r.t.Helper()
	var value struct {
		Folder string `json:"folder"`
	}
	if err := codec.DecodeJSON([]byte(result.Value), &value); err != nil {
		r.t.Fatalf("decode %q: %v", result.Value, err)
	}
	found, ok := r.host.Folders.Find(spaceID, value.Folder)
	if !ok {
		r.t.Fatalf("no folder %s", value.Folder)
	}
	return found
}

func TestNewThreadOnANewBranchProvisionsTheWorktree(t *testing.T) {
	r := newRig(t)
	result, err := r.service.Actions()[newThreadAction](r.call(), `{"where":"new-branch","name":"feat/x"}`)
	if err != nil {
		t.Fatalf("new thread: %v", err)
	}
	created := r.createdFolder(result)
	if created.Spec.Key != owner.WorktreeKey(r.repo.Dir(), *created.Spec.Path) {
		t.Fatalf("key = %q", created.Spec.Key)
	}
	if created.Spec.State.Phase != "ready" || created.Spec.Style.Label != featName {
		t.Fatalf("spec = %+v", created.Spec)
	}
	if head := r.repo.Git("-C", *created.Spec.Path, "symbolic-ref", "--short", "HEAD"); head != featName {
		t.Fatalf("head = %q", head)
	}
	started := r.host.Operations.Started()
	if len(started) != 1 {
		t.Fatalf("operations = %d", len(started))
	}
	if outcome, finished := started[0].Result(); !finished || !outcome.Succeeded {
		t.Fatalf("outcome = %+v finished %v", outcome, finished)
	}
}

func TestNewThreadOnAnExistingBranchFailsTheOperation(t *testing.T) {
	r := newRig(t)
	_, err := r.service.Actions()[newThreadAction](r.call(), `{"where":"new-branch","name":"main"}`)
	var failure problem.Error
	if !errors.As(err, &failure) {
		t.Fatalf("err = %v", err)
	}
	started := r.host.Operations.Started()
	outcome, finished := started[0].Result()
	if !finished || outcome.Succeeded {
		t.Fatalf("outcome = %+v finished %v", outcome, finished)
	}
	if outcome.Text == "" {
		t.Fatal("the failure has no reason")
	}
	listed, err := hostFolders{host: r.host}.List(spaceID)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	phases := []record.Phase{}
	for _, stored := range listed {
		phases = append(phases, stored.Spec.State.Phase)
	}
	if !slices.Equal(phases, []record.Phase{record.PhaseFailed}) {
		t.Fatalf("phases = %v", phases)
	}
}

func TestNewThreadImportGoesToTheImporter(t *testing.T) {
	r := newRig(t)
	result, err := r.service.Actions()[newThreadAction](r.call(), `{"where":"import","remote":"feature/tax","lock":true}`)
	if err != nil {
		t.Fatalf("new thread: %v", err)
	}
	if len(r.importer.requests) != 1 || r.importer.requests[0] != (intake.ImportRequest{Branch: "feature/tax", Lock: true}) {
		t.Fatalf("requests = %+v", r.importer.requests)
	}
	if result.Value != `{"folder":"imported"}` {
		t.Fatalf("result = %q", result.Value)
	}
}

func TestSlotOffersTheFooterForARepoRow(t *testing.T) {
	r := newRig(t)
	items, err := r.service.Slots()[provision.SlotNewThread](r.call())
	if err != nil || len(items) != 1 {
		t.Fatalf("items = %+v err %v", items, err)
	}
	if items[0].Footer.Submit != "git.new-thread" {
		t.Fatalf("footer = %+v", items[0].Footer)
	}
	if label := items[0].Footer.Fields[0].Kind.Options.Fixed[0].Label; label != mainName+" · this worktree" {
		t.Fatalf("label = %q", label)
	}
}

func TestSlotIsEmptyOutsideOwnedRows(t *testing.T) {
	r := newRig(t)
	call := r.call()
	call.FolderKey = filepath.Join("user", "folder")
	items, err := r.service.Slots()[provision.SlotNewThread](call)
	if err != nil || len(items) != 0 {
		t.Fatalf("items = %+v err %v", items, err)
	}
}
