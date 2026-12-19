package rootfix

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	domainfolder "github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	domainoperation "github.com/char2cs/crowbar/extensions/git/internal/fake/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/process"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/provision"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/intake"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/lineage"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/port"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/setup"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/style"
)

const (
	spaceID      = "space-1"
	ThreadID     = "thread-1"
	gitTemplate  = "git"
	MainBranch   = "main"
	RepoPrefix   = "repo:"
	WorktreeMark = "/wt:"
	BranchMark   = "/branch:"
)

type ExecGit struct {
	Exec    *process.Exec
	Failure error
}

func (g *ExecGit) Run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	if g.Failure != nil {
		return cli.Result{}, g.Failure
	}
	child, err := g.Exec.Run(process.Command{Template: gitTemplate, Args: args, Cwd: dir})
	if err != nil {
		return cli.Result{}, err
	}
	stdout, stderr := child.Output()
	exit, err := child.Wait()
	return cli.Result{Stdout: string(stdout), Stderr: string(stderr), ExitCode: int(exit)}, err
}

type gitWorktrees struct {
	Git   *ExecGit
	Calls []string
}

func (w *gitWorktrees) Create(
	repo string,
	path string,
	branch string,
	parent lineage.Parent,
) error {
	w.Calls = append(w.Calls, "create "+branch)
	return w.add(repo, "worktree", "add", "-b", branch, path, startOf(parent))
}

func (w *gitWorktrees) AddBranch(
	repo string,
	path string,
	branch string,
	start string,
) error {
	w.Calls = append(w.Calls, "add-branch "+branch+" "+start)
	return w.add(repo, "worktree", "add", "-b", branch, path, start)
}

func (w *gitWorktrees) AddExisting(
	repo string,
	path string,
	branch string,
) error {
	w.Calls = append(w.Calls, "add-existing "+branch)
	return w.add(repo, "worktree", "add", path, branch)
}

func (w *gitWorktrees) add(
	repo string,
	args ...string,
) error {
	result, err := w.Git.Run(repo, args...)
	if err != nil {
		return err
	}
	return cli.RequireSuccess("worktree add", result)
}

func startOf(parent lineage.Parent) string {
	if parent.Branch == "" {
		return "HEAD"
	}
	return parent.Branch
}

type headStarts struct{}

func (headStarts) ParentStart(
	_ string,
	parent lineage.Parent,
) string {
	return startOf(parent)
}

type TestKeys struct{}

func (TestKeys) Parse(key string) (
	owner lineage.Owner,
	found bool,
) {
	rest, found := strings.CutPrefix(key, RepoPrefix)
	if !found {
		return lineage.Owner{}, false
	}
	if root, path, split := strings.Cut(rest, WorktreeMark); split {
		return lineage.Owner{Kind: lineage.KindWorktree, Root: root, Path: path}, true
	}
	if root, branch, split := strings.Cut(rest, BranchMark); split {
		return lineage.Owner{Kind: lineage.KindPlaceholder, Root: root, Branch: branch}, true
	}
	return lineage.Owner{Kind: lineage.KindRepo, Root: rest}, true
}

func (TestKeys) Worktree(
	root string,
	path string,
) string {
	return RepoPrefix + root + WorktreeMark + path
}

type hostFolders struct {
	Host   *fake.Host
	Pinned map[string]string
}

func (f *hostFolders) AllocatePath(
	space string,
	hint string,
) (
	path string,
	err error,
) {
	if pinned, found := f.Pinned[hint]; found {
		return pinned, nil
	}
	path, err = f.Host.Folders.AllocatePath(space, hint)
	f.Pinned[hint] = path
	return path, err
}

func (f *hostFolders) Upsert(
	space string,
	spec spec.Spec,
) error {
	_, err := f.Host.Folders.Upsert(toFake(space, spec), nil)
	return err
}

func (f *hostFolders) List(space string) (
	specs []spec.Spec,
	err error,
) {
	listed, err := f.Host.Folders.List(space)
	for _, folder := range listed {
		specs = append(specs, fromFake(folder.Spec))
	}
	return specs, err
}

func toFake(
	space string,
	spec spec.Spec,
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

func fromFake(specValue domainfolder.FolderSpec) spec.Spec {
	return spec.Spec{
		Key:    specValue.Key,
		Parent: specValue.Parent,
		Path:   specValue.Path,
		Style: style.Style{
			Icon:      specValue.Style.Icon,
			Font:      style.Font(specValue.Style.Font),
			Label:     specValue.Style.Label,
			Subtext:   specValue.Style.Subtext,
			TitleFrom: style.TitleFrom(specValue.Style.TitleFrom),
			View:      specValue.Style.View,
		},
		State:     spec.State{Phase: spec.Phase(specValue.State.Phase), Detail: specValue.State.Detail},
		ForThread: specValue.ForThread,
	}
}

type hostOperation struct {
	operation *domainoperation.Operation
}

func (o hostOperation) SaveState(state string) {
	o.operation.SaveState(state)
}

func (o hostOperation) Succeed() error {
	return o.operation.Finish(domainoperation.Outcome{Succeeded: true})
}

func (o hostOperation) Fail(reason string) error {
	return o.operation.Finish(domainoperation.Outcome{Text: reason})
}

type hostOperations struct {
	Host *fake.Host
}

func (o hostOperations) Start(
	kind string,
	label string,
	folder *string,
	thread *string,
) (
	operation port.Operation,
	err error,
) {
	started, err := o.Host.Operations.Start(kind, label, folder, thread)
	if err != nil {
		return nil, err
	}
	return hostOperation{operation: started}, nil
}

type recordingImporter struct {
	Requests []intake.ImportRequest
	Key      string
}

func (i *recordingImporter) Import(
	_ invocation.Call,
	request intake.ImportRequest,
) (
	key string,
	err error,
) {
	i.Requests = append(i.Requests, request)
	return i.Key, nil
}

type sequenceNames struct {
	Queue []string
}

func (n *sequenceNames) Short() string {
	next := n.Queue[0]
	n.Queue = n.Queue[1:]
	return next
}

type recorder struct {
	Messages []string
}

func (r *recorder) Warn(message string) {
	r.Messages = append(r.Messages, message)
}

type Rig struct {
	t         *testing.T
	Repo      *fake.Repo
	Host      *fake.Host
	Git       *ExecGit
	Worktrees *gitWorktrees
	Folders   *hostFolders
	Importer  *recordingImporter
	Names     *sequenceNames
	Log       *recorder
	Service   *provision.Service
}

func NewRig(t *testing.T) (r *Rig) {
	t.Helper()
	repo := fake.NewRepo(t)
	host := fake.NewHost(t.TempDir())
	git := &ExecGit{Exec: repo.Process()}
	r = &Rig{
		t:         t,
		Repo:      repo,
		Host:      host,
		Git:       git,
		Worktrees: &gitWorktrees{Git: git},
		Folders:   &hostFolders{Host: host, Pinned: map[string]string{}},
		Importer:  &recordingImporter{Key: "imported"},
		Names:     &sequenceNames{Queue: []string{"aaaa1111", "bbbb2222"}},
		Log:       &recorder{},
	}
	r.Service = provision.New(setup.Deps{
		Git:          git,
		Worktrees:    r.Worktrees,
		ParentStarts: headStarts{},
		Keys:         TestKeys{},
		Listing:      r.Folders,
		Upserts:      r.Folders,
		Allocator:    r.Folders,
		Operations:   hostOperations{Host: host},
		Importer:     r.Importer,
		Names:        r.Names,
		Logger:       r.Log,
	})
	return r
}

func (r *Rig) RepoKey() string {
	return RepoPrefix + r.Repo.Dir()
}

func (r *Rig) Call() invocation.Call {
	return invocation.Call{SpaceID: spaceID, FolderKey: r.RepoKey(), PendingThreadID: ThreadID}
}

func (r *Rig) Folder(key string) domainfolder.Folder {
	r.t.Helper()
	folder, found := r.Host.Folders.Find(spaceID, key)
	if !found {
		r.t.Fatalf("no folder %s", key)
	}
	return folder
}

func (r *Rig) Seed(spec spec.Spec) {
	r.t.Helper()
	if err := r.Folders.Upsert(spaceID, spec); err != nil {
		r.t.Fatalf("seed %s: %v", spec.Key, err)
	}
}

func (r *Rig) Path(name string) string {
	return filepath.Join(r.t.TempDir(), name)
}

func (r *Rig) Head() string {
	return r.Repo.Git("rev-parse", MainBranch)
}

func (r *Rig) AddCalls() int {
	return len(r.Worktrees.Calls)
}

func FolderOf(
	t *testing.T,
	result answer.ActionResult,
) string {
	t.Helper()
	var value struct {
		Folder string `json:"folder"`
	}
	if err := codec.DecodeJSON([]byte(result.Value), &value); err != nil {
		t.Fatalf("decode result %q: %v", result.Value, err)
	}
	return value.Folder
}

func RequireKind(
	t *testing.T,
	err error,
	kind problem.ErrorKind,
) {
	t.Helper()
	var guestErr problem.Error
	if !errors.As(err, &guestErr) || guestErr.Kind != kind {
		t.Fatalf("err = %v, want kind %s", err, kind)
	}
}

func RequireEqual[T comparable](
	t *testing.T,
	got T,
	want T,
) {
	t.Helper()
	if got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
}
