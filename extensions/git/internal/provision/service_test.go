package provision_test

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/process"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/provision"
)

const (
	spaceID      = "space-1"
	threadID     = "thread-1"
	gitTemplate  = "git"
	mainBranch   = "main"
	repoPrefix   = "repo:"
	worktreeMark = "/wt:"
	branchMark   = "/branch:"
)

type execGit struct {
	exec    *process.Exec
	failure error
}

func (g *execGit) Run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	if g.failure != nil {
		return cli.Result{}, g.failure
	}
	child, err := g.exec.Run(process.Command{Template: gitTemplate, Args: args, Cwd: dir})
	if err != nil {
		return cli.Result{}, err
	}
	stdout, stderr := child.Output()
	exit, err := child.Wait()
	return cli.Result{Stdout: string(stdout), Stderr: string(stderr), ExitCode: int(exit)}, err
}

type gitWorktrees struct {
	git   *execGit
	calls []string
}

func (w *gitWorktrees) Create(
	repo string,
	path string,
	branch string,
	parent provision.Parent,
) error {
	w.calls = append(w.calls, "create "+branch)
	return w.add(repo, "worktree", "add", "-b", branch, path, startOf(parent))
}

func (w *gitWorktrees) AddBranch(
	repo string,
	path string,
	branch string,
	start string,
) error {
	w.calls = append(w.calls, "add-branch "+branch+" "+start)
	return w.add(repo, "worktree", "add", "-b", branch, path, start)
}

func (w *gitWorktrees) AddExisting(
	repo string,
	path string,
	branch string,
) error {
	w.calls = append(w.calls, "add-existing "+branch)
	return w.add(repo, "worktree", "add", path, branch)
}

func (w *gitWorktrees) add(
	repo string,
	args ...string,
) error {
	result, err := w.git.Run(repo, args...)
	if err != nil {
		return err
	}
	return cli.RequireSuccess("worktree add", result)
}

func startOf(parent provision.Parent) string {
	if parent.Branch == "" {
		return "HEAD"
	}
	return parent.Branch
}

type headStarts struct{}

func (headStarts) ParentStart(
	_ string,
	parent provision.Parent,
) string {
	return startOf(parent)
}

type testKeys struct{}

func (testKeys) Parse(key string) (
	owner provision.Owner,
	found bool,
) {
	rest, found := strings.CutPrefix(key, repoPrefix)
	if !found {
		return provision.Owner{}, false
	}
	if root, path, split := strings.Cut(rest, worktreeMark); split {
		return provision.Owner{Kind: provision.KindWorktree, Root: root, Path: path}, true
	}
	if root, branch, split := strings.Cut(rest, branchMark); split {
		return provision.Owner{Kind: provision.KindPlaceholder, Root: root, Branch: branch}, true
	}
	return provision.Owner{Kind: provision.KindRepo, Root: rest}, true
}

func (testKeys) Worktree(
	root string,
	path string,
) string {
	return repoPrefix + root + worktreeMark + path
}

type hostFolders struct {
	host   *fake.Host
	pinned map[string]string
}

func (f *hostFolders) AllocatePath(
	space string,
	hint string,
) (
	path string,
	err error,
) {
	if pinned, found := f.pinned[hint]; found {
		return pinned, nil
	}
	path, err = f.host.Folders.AllocatePath(space, hint)
	f.pinned[hint] = path
	return path, err
}

func (f *hostFolders) Upsert(
	space string,
	spec provision.Spec,
) error {
	_, err := f.host.Folders.Upsert(toFake(space, spec), nil)
	return err
}

func (f *hostFolders) List(space string) (
	specs []provision.Spec,
	err error,
) {
	listed, err := f.host.Folders.List(space)
	for _, folder := range listed {
		specs = append(specs, fromFake(folder.Spec))
	}
	return specs, err
}

func toFake(
	space string,
	spec provision.Spec,
) folder.FolderSpec {
	return folder.FolderSpec{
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
		State:     folder.FolderState{Phase: string(spec.State.Phase), Detail: spec.State.Detail},
		ForThread: spec.ForThread,
	}
}

func fromFake(spec folder.FolderSpec) provision.Spec {
	return provision.Spec{
		Key:    spec.Key,
		Parent: spec.Parent,
		Path:   spec.Path,
		Style: provision.Style{
			Icon:      spec.Style.Icon,
			Font:      provision.Font(spec.Style.Font),
			Label:     spec.Style.Label,
			Subtext:   spec.Style.Subtext,
			TitleFrom: provision.TitleFrom(spec.Style.TitleFrom),
			View:      spec.Style.View,
		},
		State:     provision.State{Phase: provision.Phase(spec.State.Phase), Detail: spec.State.Detail},
		ForThread: spec.ForThread,
	}
}

type hostOperation struct {
	operation *operation.Operation
}

func (o hostOperation) SaveState(state string) {
	o.operation.SaveState(state)
}

func (o hostOperation) Succeed() error {
	return o.operation.Finish(operation.Outcome{Succeeded: true})
}

func (o hostOperation) Fail(reason string) error {
	return o.operation.Finish(operation.Outcome{Text: reason})
}

type hostOperations struct {
	host *fake.Host
}

func (o hostOperations) Start(
	kind string,
	label string,
	folder *string,
	thread *string,
) (
	operation provision.Operation,
	err error,
) {
	started, err := o.host.Operations.Start(kind, label, folder, thread)
	if err != nil {
		return nil, err
	}
	return hostOperation{operation: started}, nil
}

type recordingImporter struct {
	requests []provision.ImportRequest
	key      string
}

func (i *recordingImporter) Import(
	_ guest.Call,
	request provision.ImportRequest,
) (
	key string,
	err error,
) {
	i.requests = append(i.requests, request)
	return i.key, nil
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
	t         *testing.T
	repo      *fake.Repo
	host      *fake.Host
	git       *execGit
	worktrees *gitWorktrees
	folders   *hostFolders
	importer  *recordingImporter
	names     *sequenceNames
	log       *recorder
	service   *provision.Service
}

func newRig(t *testing.T) (r *rig) {
	t.Helper()
	repo := fake.NewRepo(t)
	host := fake.NewHost(t.TempDir())
	git := &execGit{exec: repo.Process()}
	r = &rig{
		t:         t,
		repo:      repo,
		host:      host,
		git:       git,
		worktrees: &gitWorktrees{git: git},
		folders:   &hostFolders{host: host, pinned: map[string]string{}},
		importer:  &recordingImporter{key: "imported"},
		names:     &sequenceNames{queue: []string{"aaaa1111", "bbbb2222"}},
		log:       &recorder{},
	}
	r.service = provision.New(provision.Deps{
		Git:          git,
		Worktrees:    r.worktrees,
		ParentStarts: headStarts{},
		Keys:         testKeys{},
		Listing:      r.folders,
		Upserts:      r.folders,
		Allocator:    r.folders,
		Operations:   hostOperations{host: host},
		Importer:     r.importer,
		Names:        r.names,
		Logger:       r.log,
	})
	return r
}

func (r *rig) repoKey() string {
	return repoPrefix + r.repo.Dir()
}

func (r *rig) call() guest.Call {
	return guest.Call{SpaceID: spaceID, FolderKey: r.repoKey(), PendingThreadID: threadID}
}

func (r *rig) folder(key string) folder.Folder {
	r.t.Helper()
	folder, found := r.host.Folders.Find(spaceID, key)
	if !found {
		r.t.Fatalf("no folder %s", key)
	}
	return folder
}

func (r *rig) seed(spec provision.Spec) {
	r.t.Helper()
	if err := r.folders.Upsert(spaceID, spec); err != nil {
		r.t.Fatalf("seed %s: %v", spec.Key, err)
	}
}

func (r *rig) path(name string) string {
	return filepath.Join(r.t.TempDir(), name)
}

func (r *rig) head() string {
	return r.repo.Git("rev-parse", mainBranch)
}

func (r *rig) addCalls() int {
	return len(r.worktrees.calls)
}

func folderOf(
	t *testing.T,
	result guest.ActionResult,
) string {
	t.Helper()
	var value struct {
		Folder string `json:"folder"`
	}
	if err := guest.DecodeJSON([]byte(result.Value), &value); err != nil {
		t.Fatalf("decode result %q: %v", result.Value, err)
	}
	return value.Folder
}

func requireKind(
	t *testing.T,
	err error,
	kind guest.ErrorKind,
) {
	t.Helper()
	var guestErr guest.Error
	if !errors.As(err, &guestErr) || guestErr.Kind != kind {
		t.Fatalf("err = %v, want kind %s", err, kind)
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
