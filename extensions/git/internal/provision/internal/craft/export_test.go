package craft_test

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"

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
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/preview"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/lineage"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/port"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/setup"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/style"
)

func FolderOf(
	t Failer,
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
	t Failer,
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
	t Failer,
	got T,
	want T,
) {
	t.Helper()
	if got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
}

type Failer interface {
	Helper()
	Fatalf(format string, args ...any)
}

type RetryFixture struct {
	R    *Rig
	Key  string
	Path string
	Sha  string
}

func FailedFolder(
	t Failer,
	repo *fake.Repo,
	root string,
) (f RetryFixture) {
	t.Helper()
	r := NewRig(t, repo, root)
	path := r.Path("feat-x.1")
	key := NewKeys().Worktree(r.Repo.Dir(), path)
	parent := r.RepoKey()
	thread := ThreadID
	r.Seed(spec.Spec{
		Key:       key,
		Parent:    &parent,
		Path:      &path,
		Style:     style.Style{Font: style.FontText, Label: FeatBranch, TitleFrom: style.TitleFromThread},
		State:     spec.State{Phase: spec.PhaseFailed, Detail: "Crowbar restarted"},
		ForThread: &thread,
	})
	r.Folders.Pinned["feat-x"] = path
	return RetryFixture{R: r, Key: key, Path: path, Sha: r.Head()}
}

func (f RetryFixture) Call(state string) invocation.Call {
	call := f.R.Call()
	call.PendingThreadID = ""
	call.RetryOf = f.Key
	call.RetryState = state
	return call
}

func (f RetryFixture) State() string {
	return fmt.Sprintf(`{"kind":"provision","branch":%q,"sha":%q}`, FeatBranch, f.Sha)
}

const (
	spaceID    = "space-1"
	ThreadID   = "thread-1"
	MainBranch = "main"
)

type Rig struct {
	t         Failer
	root      string
	Repo      *fake.Repo
	Host      *fake.Host
	Git       *Exec
	Worktrees *Worktrees
	Folders   *Folders
	Importer  *Importer
	Names     *Names
	Log       *Recorder
	Service   provision.Service
}

func NewRig(
	t Failer,
	repo *fake.Repo,
	root string,
) (r *Rig) {
	t.Helper()
	world := fake.NewHost(root)
	git := &Exec{Exec: repo.Process()}
	r = &Rig{
		t:         t,
		root:      root,
		Repo:      repo,
		Host:      world,
		Git:       git,
		Worktrees: &Worktrees{Git: git},
		Folders:   &Folders{Host: world, Pinned: map[string]string{}},
		Importer:  &Importer{Key: "imported"},
		Names:     &Names{Queue: []string{"aaaa1111", "bbbb2222"}},
		Log:       &Recorder{},
	}
	r.Service = provision.New(setup.Deps{
		Git:          git,
		Worktrees:    r.Worktrees,
		ParentStarts: NewHeadStarts(),
		Keys:         NewKeys(),
		Listing:      r.Folders,
		Upserts:      r.Folders,
		Allocator:    r.Folders,
		Operations:   Operations{Host: world},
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

func (r *Rig) Seed(folderSpec spec.Spec) {
	r.t.Helper()
	if err := r.Folders.Upsert(spaceID, folderSpec); err != nil {
		r.t.Fatalf("seed %s: %v", folderSpec.Key, err)
	}
}

func (r *Rig) Path(name string) string {
	return filepath.Join(r.root, name)
}

func (r *Rig) Head() string {
	return r.Repo.Git("rev-parse", MainBranch)
}

func (r *Rig) AddCalls() int {
	return len(r.Worktrees.Calls)
}

const (
	NewBranchValues = `{"where":"new-branch","name":"feat/x"}`
	FeatBranch      = "feat/x"
)

func (r *Rig) NewThread(
	call invocation.Call,
	raw string,
) (
	result answer.ActionResult,
	err error,
) {
	return r.Service.Actions()[preview.SubmitAction](call, raw)
}

const (
	GitTemplate  = "git"
	RepoPrefix   = "repo:"
	WorktreeMark = "/wt:"
	BranchMark   = "/branch:"
)

type Exec struct {
	Exec    *process.Exec
	Failure error
}

func (g *Exec) Run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	if g.Failure != nil {
		return cli.Result{}, g.Failure
	}
	child, err := g.Exec.Run(process.Command{Template: GitTemplate, Args: args, Cwd: dir})
	if err != nil {
		return cli.Result{}, err
	}
	stdout, stderr := child.Output()
	exit, err := child.Wait()
	return cli.Result{Stdout: string(stdout), Stderr: string(stderr), ExitCode: int(exit)}, err
}

func startOf(parent lineage.Parent) string {
	if parent.Branch == "" {
		return "HEAD"
	}
	return parent.Branch
}

type HeadStarts func(parent lineage.Parent) string

func NewHeadStarts() HeadStarts {
	return startOf
}

func (h HeadStarts) ParentStart(
	_ string,
	parent lineage.Parent,
) string {
	return h(parent)
}

type Keys struct {
	Prefix string
}

func NewKeys() Keys {
	return Keys{Prefix: RepoPrefix}
}

func (k Keys) Parse(key string) (
	owner lineage.Owner,
	found bool,
) {
	rest, found := strings.CutPrefix(key, k.Prefix)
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

func (k Keys) Worktree(
	root string,
	path string,
) string {
	return k.Prefix + root + WorktreeMark + path
}

type Worktrees struct {
	Git   *Exec
	Calls []string
}

func (w *Worktrees) Create(
	repo string,
	path string,
	branch string,
	parent lineage.Parent,
) error {
	w.Calls = append(w.Calls, "create "+branch)
	return w.add(repo, "worktree", "add", "-b", branch, path, startOf(parent))
}

func (w *Worktrees) AddBranch(
	repo string,
	path string,
	branch string,
	start string,
) error {
	w.Calls = append(w.Calls, "add-branch "+branch+" "+start)
	return w.add(repo, "worktree", "add", "-b", branch, path, start)
}

func (w *Worktrees) AddExisting(
	repo string,
	path string,
	branch string,
) error {
	w.Calls = append(w.Calls, "add-existing "+branch)
	return w.add(repo, "worktree", "add", path, branch)
}

func (w *Worktrees) add(
	repo string,
	args ...string,
) error {
	result, err := w.Git.Run(repo, args...)
	if err != nil {
		return err
	}
	return cli.RequireSuccess("worktree add", result)
}

type Folders struct {
	Host   *fake.Host
	Pinned map[string]string
}

func (f *Folders) AllocatePath(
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

func (f *Folders) Upsert(
	space string,
	folderSpec spec.Spec,
) error {
	_, err := f.Host.Folders.Upsert(toFake(space, folderSpec), nil)
	return err
}

func (f *Folders) List(space string) (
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
	folderSpec spec.Spec,
) domainfolder.Spec {
	return domainfolder.Spec{
		SpaceID: space,
		Key:     folderSpec.Key,
		Parent:  folderSpec.Parent,
		Path:    folderSpec.Path,
		Style: domainfolder.Style{
			Icon:      folderSpec.Style.Icon,
			Font:      string(folderSpec.Style.Font),
			Label:     folderSpec.Style.Label,
			Subtext:   folderSpec.Style.Subtext,
			TitleFrom: string(folderSpec.Style.TitleFrom),
			View:      folderSpec.Style.View,
		},
		State:     domainfolder.State{Phase: string(folderSpec.State.Phase), Detail: folderSpec.State.Detail},
		ForThread: folderSpec.ForThread,
	}
}

func fromFake(specValue domainfolder.Spec) spec.Spec {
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

type Importer struct {
	Requests []intake.ImportRequest
	Key      string
}

func (i *Importer) Import(
	_ invocation.Call,
	request intake.ImportRequest,
) (
	key string,
	err error,
) {
	i.Requests = append(i.Requests, request)
	return i.Key, nil
}

type Names struct {
	Queue []string
}

func (n *Names) Short() string {
	next := n.Queue[0]
	n.Queue = n.Queue[1:]
	return next
}

type Operation struct {
	Started *domainoperation.Operation
}

func (o Operation) SaveState(state string) {
	o.Started.SaveState(state)
}

func (o Operation) Succeed() error {
	return o.Started.Finish(domainoperation.Outcome{Succeeded: true})
}

func (o Operation) Fail(reason string) error {
	return o.Started.Finish(domainoperation.Outcome{Text: reason})
}

type Operations struct {
	Host *fake.Host
}

func (o Operations) Start(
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
	return Operation{Started: started}, nil
}

type Recorder struct {
	Messages []string
}

func (r *Recorder) Warn(message string) {
	r.Messages = append(r.Messages, message)
}

func (w *Worktrees) ResolveHolder(
	string,
	string,
) (
	holder checkout.Holder,
	err error,
) {
	return checkout.Holder{Kind: checkout.Free}, nil
}
