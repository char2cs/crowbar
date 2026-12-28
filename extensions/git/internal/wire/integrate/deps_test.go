package integrate_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	combine "github.com/char2cs/crowbar/extensions/git/internal/integrate/combine"
	lifecycle "github.com/char2cs/crowbar/extensions/git/internal/integrate/lifecycle"
	refuse "github.com/char2cs/crowbar/extensions/git/internal/integrate/refuse"
	reparent "github.com/char2cs/crowbar/extensions/git/internal/integrate/reparent"
	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	veto "github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
	port "github.com/char2cs/crowbar/extensions/git/internal/worktree/port"

	"go.bytecodealliance.org/cm"

	witoperations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/operations"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	cliport "github.com/char2cs/crowbar/extensions/git/internal/cli/port"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	hostoperation "github.com/char2cs/crowbar/extensions/git/internal/host/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate"
	"github.com/char2cs/crowbar/extensions/git/internal/merge"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/integrate"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/folder"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/gitport"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/operation"
)

const (
	spaceID    = "space-1"
	mainBranch = "main"
)

type (
	startResult = cm.Result[witoperations.ErrorShape, witoperations.Operation, types.Error]
	unitResult  = cm.Result[types.Error, struct{}, types.Error]
)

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
	found.Spec.State = folder.State{Phase: string(state.Phase), Detail: state.Detail}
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
			State:   spec.State{Phase: spec.Phase(item.State.Phase), Detail: item.State.Detail},
		},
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
	started hostoperation.Operation,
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

func (h hostOperations) started(handle witoperations.Operation) *operation.Operation {
	return h.host.Operations.Started()[int(handle)-1]
}

func outcomeOf(outcome witoperations.Outcome) operation.Outcome {
	if failed := outcome.Failed(); failed != nil {
		return operation.Outcome{Text: *failed}
	}
	if note := outcome.Succeeded().Some(); note != nil {
		return operation.Outcome{Succeeded: true, Text: *note}
	}
	return operation.Outcome{Succeeded: true}
}

type worktreeRunner struct {
	git gitport.Git
}

func (r worktreeRunner) Run(req port.Request) (
	result port.Result,
	err error,
) {
	out, err := r.git.Run(req.Cwd, req.Args...)
	return port.Result{Stdout: out.Stdout, Stderr: out.Stderr, ExitCode: out.ExitCode}, err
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
	ownerKey string,
	action scope.Operation,
) error {
	if c.failure != nil {
		return c.failure
	}
	if c.refused[ownerKey] {
		return veto.RefusedError{Operation: action, Reason: "locked"}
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

type rig struct {
	t         *testing.T
	repo      *fake.Repo
	host      *fake.Host
	git       gitport.Git
	locks     lockChecker
	threads   idleThreads
	listing   storedFolders
	refresher *refreshedFolders
	log       *warnings
	ports     wire.Ports
}

func newRig(t *testing.T) (r *rig) {
	t.Helper()
	repo := fake.NewRepo(t)
	host := fake.NewHost(t.TempDir())
	git := gitport.Git{Exec: repo.Process()}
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

func (r *rig) deps() lifecycle.Deps {
	r.ports.Locks = r.locks
	r.ports.Threads = r.threads
	r.ports.Listing = r.listing
	return wire.NewDeps(r.ports)
}

func (r *rig) repoKey() string {
	return owner.RepoKey(r.repo.Dir())
}

func (r *rig) seed(
	key string,
	parent string,
	path string,
) {
	r.t.Helper()
	item := folder.Spec{SpaceID: spaceID, Key: key, Path: &path, State: folder.State{Phase: folder.PhaseReady}}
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
	key = owner.WorktreeKey(r.repo.Dir(), path)
	r.seed(key, parent, path)
	return key, path
}

func (r *rig) setup() {
	r.t.Helper()
	r.seed(r.repoKey(), "", r.repo.Dir())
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

func TestMergeThroughTheWiredDepsLandsTheChildInItsParent(t *testing.T) {
	r := newRig(t)
	r.setup()
	key, _ := r.branch("feat", r.repoKey())
	result, err := integrate.New(r.deps()).Merge(combine.MergeRequest{Space: spaceID, Key: key})
	if err != nil {
		t.Fatalf("Merge: %v", err)
	}
	requireEqual(t, result.ConflictsPending, false)
	requireEqual(t, result.ParentTip, r.repo.Git("rev-parse", mainBranch))
	requireEqual(t, strings.Contains(r.repo.Git("log", "--format=%s", mainBranch), "feat"), true)
	started := r.host.Operations.Started()
	requireEqual(t, len(started), 1)
	outcome, finished := started[0].Result()
	requireEqual(t, finished && outcome.Succeeded, true)
}

func TestMergeThroughTheWiredDepsRefusesALockedParent(t *testing.T) {
	r := newRig(t)
	r.setup()
	key, _ := r.branch("feat", r.repoKey())
	r.locks.refused[r.repoKey()] = true
	_, err := integrate.New(r.deps()).Merge(combine.MergeRequest{Space: spaceID, Key: key})
	var refused refuse.Error
	if !errors.As(err, &refused) || refused.Reason != "parent is locked" {
		t.Fatalf("err = %v, want the parent-is-locked refusal", err)
	}
	requireEqual(t, len(r.host.Operations.Started()), 0)
}

func TestReparentThroughTheWiredDepsReplaysTheChildOntoTheNewParent(t *testing.T) {
	r := newRig(t)
	r.setup()
	parentKey, parentPath := r.branch("base", r.repoKey())
	r.repo.Git("-C", parentPath, "commit", "--allow-empty", "-m", "base two")
	childKey, childPath := r.branch("child", r.repoKey())
	result, err := integrate.New(r.deps()).Reparent(reparent.Request{Space: spaceID, Key: childKey, ToOwnedKey: parentKey})
	if err != nil {
		t.Fatalf("Reparent: %v", err)
	}
	requireEqual(t, result.Moved && !result.ConflictsPending, true)
	moved, _ := r.host.Folders.Find(spaceID, childKey)
	requireEqual(t, *moved.Spec.Parent, parentKey)
	requireEqual(t, r.repo.Git("-C", childPath, "rev-parse", "HEAD~1"), r.repo.Git("rev-parse", "base"))
}

type selectionCase struct {
	name    string
	setup   func(*fake.Repo)
	before  [][]string
	chosen  []string
	skipped []string
	refusal string
	want    []string
}

func (tc selectionCase) run(t *testing.T) {
	r := newRig(t)
	r.setup()
	r.repo.Write("b.txt", "1\n2\n3\n4\n5\n")
	r.repo.Git("add", "b.txt")
	r.repo.Git("commit", "--quiet", "-m", "b")
	tc.setup(r.repo)
	for _, piece := range tc.before {
		if err := r.act("git.stage", r.repoKey(), map[string]any{"paths": piece}); err != nil {
			t.Fatalf("stage: %v", err)
		}
	}
	err := r.commit(r.repoKey(), tc.chosen, tc.skipped)
	if tc.refusal != "" {
		requireRefusal(t, err, tc.refusal)
		return
	}
	if err != nil {
		t.Fatalf("commit: %v", err)
	}
	listed := r.repo.Git("show", "--no-renames", "--name-status", "--format=", "HEAD")
	got := strings.Split(strings.ReplaceAll(listed, "\t", " "), "\n")
	slices.Sort(got)
	if !slices.Equal(got, tc.want) {
		t.Fatalf("committed %q, want %q", got, tc.want)
	}
}

func (r *rig) commit(
	key string,
	chosen []string,
	skipped []string,
) error {
	r.t.Helper()
	return r.act("git.commit", key, map[string]any{"message": "chosen", "paths": chosen, "skipped": skipped})
}

func (r *rig) act(
	name string,
	key string,
	request map[string]any,
) error {
	r.t.Helper()
	values, err := json.Marshal(request)
	if err != nil {
		r.t.Fatalf("encode %s: %v", name, err)
	}
	actions, _ := integrate.New(r.deps()).Actions()
	_, err = actions[name](invocation.Call{SpaceID: spaceID, OwnedFolder: key}, string(values))
	return err
}

func requireRefusal(
	t *testing.T,
	err error,
	reason string,
) {
	t.Helper()
	var refused problem.Error
	if !errors.As(err, &refused) || refused.Message != reason {
		t.Fatalf("err = %v, want refusal %q", err, reason)
	}
}

func mergeInProgress(r *fake.Repo) {
	r.Git("checkout", "--quiet", "-b", "other")
	r.Write("b.txt", "from other\n")
	r.Git("commit", "--quiet", "-am", "other")
	r.Git("checkout", "--quiet", "main")
	r.Git("merge", "--quiet", "--no-ff", "--no-commit", "other")
	r.Write("mine.txt", "mine\n")
}

func TestCommitTakesExactlyTheChosenFiles(t *testing.T) {
	edit := func(r *fake.Repo) { r.Write("a.txt", "edited\n") }
	cases := []selectionCase{
		{
			name:    "a staged file that was not chosen stays out",
			setup:   func(r *fake.Repo) { edit(r); r.Write("c.txt", "c\n"); r.Git("add", "c.txt") },
			chosen:  []string{"a.txt"},
			skipped: []string{"c.txt"},
			want:    []string{"M a.txt"},
		},
		{
			name:   "a staged deletion",
			setup:  func(r *fake.Repo) { r.Git("rm", "--quiet", "b.txt") },
			chosen: []string{"b.txt"},
			want:   []string{"D b.txt"},
		},
		{
			name:    "a staged deletion that was not chosen stays out",
			setup:   func(r *fake.Repo) { edit(r); r.Git("rm", "--quiet", "b.txt") },
			chosen:  []string{"a.txt"},
			skipped: []string{"b.txt"},
			want:    []string{"M a.txt"},
		},
		{
			name:   "a file written again after its staged deletion",
			setup:  func(r *fake.Repo) { r.Git("rm", "--quiet", "b.txt"); r.Write("b.txt", "again\n") },
			chosen: []string{"b.txt"},
			want:   []string{"M b.txt"},
		},
		{
			name:   "a chosen rename takes its old name along",
			setup:  func(r *fake.Repo) { r.Git("mv", "b.txt", "moved.txt") },
			chosen: []string{"moved.txt"},
			want:   []string{"A moved.txt", "D b.txt"},
		},
		{
			name:    "a rename that was not chosen stays out whole",
			setup:   func(r *fake.Repo) { edit(r); r.Git("mv", "b.txt", "moved.txt") },
			chosen:  []string{"a.txt"},
			skipped: []string{"moved.txt", "b.txt"},
			want:    []string{"M a.txt"},
		},
		{
			name:   "files sent in pieces are one commit",
			setup:  func(r *fake.Repo) { edit(r); r.Write("c.txt", "c\n"); r.Write("d.txt", "d\n") },
			before: [][]string{{"a.txt"}, {"c.txt"}},
			chosen: []string{"d.txt"},
			want:   []string{"A c.txt", "A d.txt", "M a.txt"},
		},
		{
			name: "an ignored file stays on disk when its removal is committed",
			setup: func(r *fake.Repo) {
				r.Write(".git/info/exclude", "b.txt\n")
				r.Git("rm", "--quiet", "--cached", "b.txt")
			},
			chosen: []string{"b.txt"},
			want:   []string{"D b.txt"},
		},
		{
			name: "a folder in the place of a file",
			setup: func(r *fake.Repo) {
				r.Git("rm", "--quiet", "b.txt")
				r.Write("b.txt/new", "n\n")
			},
			chosen: []string{"b.txt/new"},
			want:   []string{"A b.txt/new", "D b.txt"},
		},
		{
			name: "a repository inside the folder is taken as a link to its commit",
			setup: func(r *fake.Repo) {
				r.Git("init", "--quiet", "nest")
				r.Git("-C", "nest", "-c", "user.name=n", "-c", "user.email=n@example.com", "commit", "--quiet", "--allow-empty", "-m", "n")
			},
			chosen: []string{"nest/"},
			want:   []string{"A nest"},
		},
		{
			name:   "a staged change nobody was offered stays staged",
			setup:  func(r *fake.Repo) { edit(r); r.Git("rm", "--quiet", "b.txt") },
			chosen: []string{"a.txt"},
			want:   []string{"D b.txt", "M a.txt"},
		},
		{
			name: "names that look like patterns are taken literally",
			setup: func(r *fake.Repo) {
				r.Write("[id].txt", "pattern\n")
				r.Write("d.txt", "plain\n")
				r.Git("add", ".")
			},
			chosen:  []string{"d.txt"},
			skipped: []string{"[id].txt"},
			want:    []string{"A d.txt"},
		},
		{
			name: "the other way round",
			setup: func(r *fake.Repo) {
				r.Write("[id].txt", "pattern\n")
				r.Write("d.txt", "plain\n")
				r.Git("add", ".")
			},
			chosen:  []string{"[id].txt"},
			skipped: []string{"d.txt"},
			want:    []string{"A [id].txt"},
		},
		{
			name:    "a merge in progress is not committed in part",
			setup:   mergeInProgress,
			chosen:  []string{"mine.txt"},
			skipped: []string{"b.txt"},
			refusal: "A merge is in progress — commit all of its files together.",
		},
		{
			name:   "a merge in progress is committed whole",
			setup:  mergeInProgress,
			chosen: []string{"b.txt", "mine.txt"},
			want:   []string{"AA mine.txt"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
