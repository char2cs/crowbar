package branchout_test

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/branchout"
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

const (
	spaceID       = "space-1"
	threadID      = "thread-1"
	turnID        = "turn-1"
	gitTemplate   = "git"
	mainBranch    = "main"
	repoPrefix    = "repo:"
	worktreeMark  = "/wt:"
	branchMark    = "/branch:"
	noticeSurface = "thread.notices"
	cutAction     = "git.branch-out-cut"
	retryAction   = "git.branch-out-retry"
	oldBranch     = "old-name"
	cutBranch     = "feat"
	cutValues     = `{"branch":"feat"}`
)

type execGit struct {
	exec    *fake.Exec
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
	child, err := g.exec.Run(fake.Command{Template: gitTemplate, Args: args, Cwd: dir})
	if err != nil {
		return cli.Result{}, err
	}
	stdout, stderr := child.Output()
	exit, err := child.Wait()
	return cli.Result{Stdout: string(stdout), Stderr: string(stderr), ExitCode: int(exit)}, err
}

type gitWorktrees struct {
	git     *execGit
	failure error
	removed []string
}

func (w *gitWorktrees) AddBranch(
	repo string,
	path string,
	branch string,
	start string,
) (
	sha string,
	err error,
) {
	if w.failure != nil {
		return "", w.failure
	}
	resolved, err := w.git.Run(repo, "rev-parse", start)
	if err != nil {
		return "", err
	}
	if _, err = w.run(repo, "worktree", "add", path, "-b", branch, start); err != nil {
		return "", err
	}
	return strings.TrimSpace(resolved.Stdout), nil
}

func (w *gitWorktrees) Remove(
	repo string,
	path string,
) {
	w.removed = append(w.removed, path)
	_, _ = w.run(repo, "worktree", "remove", "--force", path)
}

func (w *gitWorktrees) run(
	repo string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	result, err = w.git.Run(repo, args...)
	if err != nil {
		return cli.Result{}, err
	}
	return result, cli.RequireSuccess(args[0], result)
}

type testKeys struct{}

func (testKeys) Parse(key string) (
	owner branchout.Owner,
	found bool,
) {
	rest, found := strings.CutPrefix(key, repoPrefix)
	if !found {
		return branchout.Owner{}, false
	}
	if root, path, split := strings.Cut(rest, worktreeMark); split {
		return branchout.Owner{Kind: branchout.KindWorktree, Root: root, Path: path}, true
	}
	if root, _, split := strings.Cut(rest, branchMark); split {
		return branchout.Owner{Kind: branchout.KindPlaceholder, Root: root}, true
	}
	return branchout.Owner{Kind: branchout.KindRepo, Root: rest}, true
}

func (testKeys) Worktree(
	root string,
	path string,
) string {
	return repoPrefix + root + worktreeMark + path
}

type hostThreads struct {
	host    *fake.Host
	pending map[string]string
	failed  map[string]string
}

func (t *hostThreads) Get(id string) (
	thread branchout.Thread,
	err error,
) {
	info, err := t.host.Threads.Get(id)
	if err != nil {
		return branchout.Thread{}, err
	}
	if info.LastTurn != nil {
		thread.LastTurn = info.LastTurn.ID
	}
	thread.PendingMove = t.pending[id]
	thread.MoveFailed = t.failed[id]
	return thread, nil
}

func (t *hostThreads) Move(
	thread string,
	folder string,
	prepare string,
	values string,
) error {
	if err := t.host.Threads.Move(thread, folder, &prepare, &values); err != nil {
		return err
	}
	t.pending[thread] = folder
	return nil
}

type hostNotices struct {
	host *fake.Host
}

func (n hostNotices) Set(
	thread string,
	notice branchout.Notice,
) error {
	stored := fake.Notice{Text: notice.Text, Tone: string(notice.Tone)}
	if notice.Action != "" {
		stored.Action = &notice.Action
	}
	if notice.TurnID != "" {
		stored.TurnID = &notice.TurnID
	}
	for _, param := range notice.Params {
		stored.Params = append(stored.Params, fake.Pair{Key: param.Key, Value: param.Value})
	}
	return n.host.Decorations.Set(noticeTarget(thread), noticeSurface, []fake.Decoration{{Notice: &stored}})
}

func (n hostNotices) Get(thread string) (
	notice branchout.Notice,
	found bool,
	err error,
) {
	items := n.host.Decorations.Get(noticeTarget(thread), noticeSurface)
	if len(items) == 0 {
		return branchout.Notice{}, false, nil
	}
	stored := items[0].Notice
	notice = branchout.Notice{Text: stored.Text, Tone: branchout.Tone(stored.Tone)}
	if stored.Action != nil {
		notice.Action = *stored.Action
	}
	if stored.TurnID != nil {
		notice.TurnID = *stored.TurnID
	}
	for _, pair := range stored.Params {
		notice.Params = append(notice.Params, branchout.Param{Key: pair.Key, Value: pair.Value})
	}
	return notice, true, nil
}

func noticeTarget(thread string) fake.Target {
	return fake.Target{Kind: fake.TargetThread, ID: thread}
}

type hostFolders struct {
	host *fake.Host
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

func (f hostFolders) Upsert(
	space string,
	spec branchout.Spec,
) error {
	_, err := f.host.Folders.Upsert(toFake(space, spec), nil)
	return err
}

func (f hostFolders) Remove(
	space string,
	key string,
) error {
	return f.host.Folders.Remove(space, key)
}

func (f hostFolders) List(space string) (
	specs []branchout.Spec,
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
	spec branchout.Spec,
) fake.FolderSpec {
	return fake.FolderSpec{
		SpaceID: space,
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

func fromFake(spec fake.FolderSpec) branchout.Spec {
	return branchout.Spec{
		Key:    spec.Key,
		Parent: spec.Parent,
		Path:   spec.Path,
		Style: branchout.Style{
			Icon:      spec.Style.Icon,
			Font:      branchout.Font(spec.Style.Font),
			Label:     spec.Style.Label,
			Subtext:   spec.Style.Subtext,
			TitleFrom: branchout.TitleFrom(spec.Style.TitleFrom),
			View:      spec.Style.View,
		},
		State:     branchout.State{Phase: branchout.Phase(spec.State.Phase), Detail: spec.State.Detail},
		ForThread: spec.ForThread,
	}
}

type hostOperation struct {
	operation *fake.Operation
}

func (o hostOperation) Succeed() error {
	return o.operation.Finish(fake.Outcome{Succeeded: true})
}

func (o hostOperation) Fail(reason string) error {
	return o.operation.Finish(fake.Outcome{Text: reason})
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
	operation branchout.Operation,
	err error,
) {
	started, err := o.host.Operations.Start(kind, label, folder, thread)
	if err != nil {
		return nil, err
	}
	return hostOperation{operation: started}, nil
}

type sequenceNames struct {
	queue []string
}

func (n *sequenceNames) Short() string {
	next := n.queue[0]
	n.queue = n.queue[1:]
	return next
}

type lockSet struct {
	locked map[string]bool
}

func (l lockSet) Locked(owner string) (
	locked bool,
	err error,
) {
	return l.locked[owner], nil
}

type recordingChips struct {
	refreshed []string
}

func (c *recordingChips) Refresh(
	_ string,
	folder string,
) error {
	c.refreshed = append(c.refreshed, folder)
	return nil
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
	threads   *hostThreads
	git       *execGit
	worktrees *gitWorktrees
	names     *sequenceNames
	locks     lockSet
	chips     *recordingChips
	log       *recorder
	service   *branchout.Service
}

func newRig(t *testing.T) (r *rig) {
	t.Helper()
	repo := fake.NewRepo(t)
	host := fake.NewHost(t.TempDir())
	git := &execGit{exec: repo.Process()}
	turn := fake.TurnInfo{ID: turnID}
	host.Threads.Seed(fake.ThreadInfo{ID: threadID, SpaceID: spaceID, State: "idle", LastTurn: &turn}, "")
	r = &rig{
		t:         t,
		repo:      repo,
		host:      host,
		threads:   &hostThreads{host: host, pending: map[string]string{}, failed: map[string]string{}},
		git:       git,
		worktrees: &gitWorktrees{git: git},
		names:     &sequenceNames{queue: []string{"aaaa1111", "bbbb2222"}},
		locks:     lockSet{locked: map[string]bool{}},
		chips:     &recordingChips{},
		log:       &recorder{},
	}
	r.service = branchout.New(branchout.Deps{
		Threads:    r.threads,
		Notices:    hostNotices{host: host},
		Folders:    hostFolders{host: host},
		Allocator:  hostFolders{host: host},
		Keys:       testKeys{},
		Git:        git,
		Worktrees:  r.worktrees,
		Operations: hostOperations{host: host},
		Names:      r.names,
		Locks:      r.locks,
		Chips:      r.chips,
		Logger:     r.log,
	})
	return r
}

func (r *rig) repoKey() string {
	return repoPrefix + r.repo.Dir()
}

func (r *rig) call() invocation.Call {
	return invocation.Call{
		SpaceID:   spaceID,
		FolderKey: r.repoKey(),
		ThreadID:  threadID,
		CWD:       r.repo.Dir(),
	}
}

func (r *rig) callAt(key string) invocation.Call {
	call := r.call()
	call.FolderKey = key
	return call
}

func (r *rig) queue() (
	key string,
	path string,
) {
	r.t.Helper()
	path = r.path("feat")
	key = repoPrefix + r.repo.Dir() + worktreeMark + path
	r.threads.pending[threadID] = key
	return key, path
}

func (r *rig) worktree() (
	key string,
	path string,
) {
	r.t.Helper()
	path = r.path("old")
	r.repo.Git("worktree", "add", path, "-b", oldBranch)
	key = repoPrefix + r.repo.Dir() + worktreeMark + path
	spec := fake.FolderSpec{
		SpaceID: spaceID,
		Key:     key,
		Path:    &path,
		Style:   fake.Style{Font: "text", Label: oldBranch, TitleFrom: "thread"},
		State:   fake.FolderState{Phase: fake.PhaseReady},
	}
	if _, err := r.host.Folders.Upsert(spec, nil); err != nil {
		r.t.Fatalf("seed: %v", err)
	}
	return key, path
}

func (r *rig) drawThreadAsFolder() {
	r.t.Helper()
	thread := threadID
	spec := fake.FolderSpec{SpaceID: spaceID, Key: r.repoKey(), ForThread: &thread}
	if _, err := r.host.Folders.Upsert(spec, nil); err != nil {
		r.t.Fatalf("seed: %v", err)
	}
}

func (r *rig) fail(call fake.CallName) {
	r.host.Faults.Inject(call, fake.NewError(fake.KindFailed, "boom"), 1)
}

func (r *rig) operation() (
	started *fake.Operation,
	outcome fake.Outcome,
) {
	r.t.Helper()
	operations := r.host.Operations.Started()
	if len(operations) != 1 {
		r.t.Fatalf("operations = %d, want one", len(operations))
	}
	outcome, finished := operations[0].Result()
	requireEqual(r.t, finished, true)
	return operations[0], outcome
}

func (r *rig) requireQueued(branch string) {
	r.t.Helper()
	moves := r.host.Threads.Moves()
	allocations := r.host.Folders.Allocations()
	if len(moves) != 1 || len(allocations) != 1 {
		r.t.Fatalf("moves = %+v, allocations = %+v, want one each", moves, allocations)
	}
	requireEqual(r.t, allocations[0].Hint, strings.ReplaceAll(branch, "/", "-"))
	requireEqual(r.t, moves[0].Folder, r.repoKey()+worktreeMark+allocations[0].Path)
	requireEqual(r.t, *moves[0].Prepare, cutAction)
	requireEqual(r.t, *moves[0].PrepareValues, `{"branch":"`+branch+`"}`)
}

func (r *rig) requireNothingQueued() {
	r.t.Helper()
	requireEqual(r.t, len(r.host.Threads.Moves()), 0)
	requireEqual(r.t, len(r.host.Folders.Allocations()), 0)
}

func (r *rig) notice() fake.Notice {
	r.t.Helper()
	items := r.host.Decorations.Get(noticeTarget(threadID), noticeSurface)
	if len(items) != 1 || items[0].Notice == nil {
		r.t.Fatalf("notices = %+v, want one notice", items)
	}
	return *items[0].Notice
}

func (r *rig) folder(key string) (
	folder fake.Folder,
	found bool,
) {
	return r.host.Folders.Find(spaceID, key)
}

func (r *rig) path(name string) string {
	return filepath.Join(r.t.TempDir(), name)
}

func (r *rig) head() string {
	return r.repo.Git("rev-parse", mainBranch)
}

func requireKind(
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
