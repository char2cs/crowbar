package branchout_test

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/branchout"
	branchoutnotice "github.com/char2cs/crowbar/extensions/git/internal/branchout/notice"
	branchoutowner "github.com/char2cs/crowbar/extensions/git/internal/branchout/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/record"
	branchoutthread "github.com/char2cs/crowbar/extensions/git/internal/branchout/thread"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/work"
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	fakefolder "github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/pair"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/process"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/thread"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/turn"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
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
	owner branchoutowner.Owner,
	found bool,
) {
	rest, found := strings.CutPrefix(key, repoPrefix)
	if !found {
		return branchoutowner.Owner{}, false
	}
	if root, path, split := strings.Cut(rest, worktreeMark); split {
		return branchoutowner.Owner{Kind: branchoutowner.KindWorktree, Root: root, Path: path}, true
	}
	if root, _, split := strings.Cut(rest, branchMark); split {
		return branchoutowner.Owner{Kind: branchoutowner.KindPlaceholder, Root: root}, true
	}
	return branchoutowner.Owner{Kind: branchoutowner.KindRepo, Root: rest}, true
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
	thread branchoutthread.Thread,
	err error,
) {
	info, err := t.host.Threads.Get(id)
	if err != nil {
		return branchoutthread.Thread{}, err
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
	notice branchoutnotice.Notice,
) error {
	stored := view.Notice{Text: notice.Text, Tone: string(notice.Tone)}
	if notice.Action != "" {
		stored.Action = &notice.Action
	}
	if notice.TurnID != "" {
		stored.TurnID = &notice.TurnID
	}
	for _, param := range notice.Params {
		stored.Params = append(stored.Params, pair.Pair{Key: param.Key, Value: param.Value})
	}
	return n.host.Decorations.Set(noticeTarget(thread), noticeSurface, []decoration.Decoration{{Notice: &stored}})
}

func (n hostNotices) Get(thread string) (
	notice branchoutnotice.Notice,
	found bool,
	err error,
) {
	items := n.host.Decorations.Get(noticeTarget(thread), noticeSurface)
	if len(items) == 0 {
		return branchoutnotice.Notice{}, false, nil
	}
	stored := items[0].Notice
	notice = branchoutnotice.Notice{Text: stored.Text, Tone: branchoutnotice.Tone(stored.Tone)}
	if stored.Action != nil {
		notice.Action = *stored.Action
	}
	if stored.TurnID != nil {
		notice.TurnID = *stored.TurnID
	}
	for _, pair := range stored.Params {
		notice.Params = append(notice.Params, branchoutnotice.Param{Key: pair.Key, Value: pair.Value})
	}
	return notice, true, nil
}

func noticeTarget(thread string) view.Target {
	return view.Target{Kind: view.TargetThread, ID: thread}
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
	spec record.Spec,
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
	specs []record.Spec,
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
	spec record.Spec,
) fakefolder.FolderSpec {
	return fakefolder.FolderSpec{
		SpaceID: space,
		Key:     spec.Key,
		Parent:  spec.Parent,
		Path:    spec.Path,
		Style: fakefolder.Style{
			Icon:      spec.Style.Icon,
			Font:      string(spec.Style.Font),
			Label:     spec.Style.Label,
			Subtext:   spec.Style.Subtext,
			TitleFrom: string(spec.Style.TitleFrom),
			View:      spec.Style.View,
		},
		State:     fakefolder.FolderState{Phase: string(spec.State.Phase), Detail: spec.State.Detail},
		ForThread: spec.ForThread,
	}
}

func fromFake(spec fakefolder.FolderSpec) record.Spec {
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

type hostOperation struct {
	operation *operation.Operation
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
	operation work.Operation,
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
	turn := turn.TurnInfo{ID: turnID}
	host.Threads.Seed(thread.ThreadInfo{ID: threadID, SpaceID: spaceID, State: "idle", LastTurn: &turn}, "")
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

func (r *rig) call() guest.Call {
	return guest.Call{
		SpaceID:   spaceID,
		FolderKey: r.repoKey(),
		ThreadID:  threadID,
		CWD:       r.repo.Dir(),
	}
}

func (r *rig) callAt(key string) guest.Call {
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
	spec := fakefolder.FolderSpec{
		SpaceID: spaceID,
		Key:     key,
		Path:    &path,
		Style:   fakefolder.Style{Font: "text", Label: oldBranch, TitleFrom: "thread"},
		State:   fakefolder.FolderState{Phase: fakefolder.PhaseReady},
	}
	if _, err := r.host.Folders.Upsert(spec, nil); err != nil {
		r.t.Fatalf("seed: %v", err)
	}
	return key, path
}

func (r *rig) drawThreadAsFolder() {
	r.t.Helper()
	thread := threadID
	spec := fakefolder.FolderSpec{SpaceID: spaceID, Key: r.repoKey(), ForThread: &thread}
	if _, err := r.host.Folders.Upsert(spec, nil); err != nil {
		r.t.Fatalf("seed: %v", err)
	}
}

func (r *rig) fail(call fault.CallName) {
	r.host.Faults.Inject(call, fault.NewError(fault.KindFailed, "boom"), 1)
}

func (r *rig) operation() (
	started *operation.Operation,
	outcome operation.Outcome,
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

func (r *rig) notice() view.Notice {
	r.t.Helper()
	items := r.host.Decorations.Get(noticeTarget(threadID), noticeSurface)
	if len(items) != 1 || items[0].Notice == nil {
		r.t.Fatalf("notices = %+v, want one notice", items)
	}
	return *items[0].Notice
}

func (r *rig) folder(key string) (
	folder fakefolder.Folder,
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

func TestCutReturnsTheNoteForTheMoveReminder(t *testing.T) {
	r := newRig(t)
	r.queue()
	fork := r.head()
	result, err := r.service.Cut(r.call(), cutValues)
	if err != nil {
		t.Fatalf("Cut: %v", err)
	}
	var value struct {
		Note string `json:"note"`
	}
	if err = guest.DecodeJSON([]byte(result.Value), &value); err != nil {
		t.Fatalf("decode %q: %v", result.Value, err)
	}
	requireEqual(t, value.Note, "You are on branch feat, which starts from commit "+fork+". This branch is yours: "+
		"if its name does not say what the work is, rename it with set_branch_name to a short descriptive one.")
	requireEqual(t, result.Then == nil, true)
}

func TestNoteResultCodec(t *testing.T) {
	result, err := branchout.NoteResult(`say "hi"`)
	if err != nil {
		t.Fatalf("note result: %v", err)
	}
	requireEqual(t, result.Value, `{"note":"say \"hi\""}`)
}

func TestCutNeedsWellFormedValues(t *testing.T) {
	tests := []string{`{`, `{}`, ``, `{"branch":""}`}
	for _, values := range tests {
		t.Run(values, func(t *testing.T) {
			r := newRig(t)
			r.queue()
			_, err := r.service.Cut(r.call(), values)
			requireKind(t, err, guest.KindInvalid)
			requireEqual(t, len(r.host.Operations.Started()), 0)
		})
	}
}

func TestRetryNeedsWellFormedValues(t *testing.T) {
	r := newRig(t)
	_, err := r.service.Retry(r.call(), `{`)
	requireKind(t, err, guest.KindInvalid)
	r.requireNothingQueued()
}

func TestRetryGeneratesANameWhenTheNoticeCarriedNone(t *testing.T) {
	r := newRig(t)
	if _, err := r.service.Retry(r.call(), ``); err != nil {
		t.Fatalf("Retry: %v", err)
	}
	r.requireQueued("chat-aaaa1111")
}

func TestCutValuesCodec(t *testing.T) {
	encoded, err := branchout.EncodeCutValues("feat")
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	requireEqual(t, encoded, `{"branch":"feat"}`)
	branch, err := branchout.DecodeCutValues(encoded)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	requireEqual(t, branch, "feat")
	_, err = branchout.DecodeCutValues(`{"branch":3}`)
	requireKind(t, err, guest.KindInvalid)
}

type unusable struct {
	name   string
	queued bool
	call   func(r *rig) guest.Call
	fault  fault.CallName
	want   guest.ErrorKind
}

func TestCutRejectsWhatItCannotRun(t *testing.T) {
	tests := []unusable{
		{name: "nothing pending", call: (*rig).call, want: guest.KindInvalid},
		{name: "no working directory", queued: true, call: withoutCheckout, want: guest.KindInvalid},
		{name: "no folder to hang the branch under", queued: true, call: withoutFolder, want: guest.KindInvalid},
		{name: "thread unreadable", queued: true, call: (*rig).call, fault: fault.CallThreadsGet, want: guest.KindFailed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireUnusable(t, tt)
		})
	}
}

func withoutCheckout(r *rig) guest.Call {
	call := r.call()
	call.CWD = ""
	return call
}

func withoutFolder(r *rig) guest.Call {
	call := r.call()
	call.FolderKey = ""
	return call
}

func requireUnusable(
	t *testing.T,
	tt unusable,
) {
	t.Helper()
	r := newRig(t)
	if tt.queued {
		r.queue()
	}
	if tt.fault != "" {
		r.fail(tt.fault)
	}
	_, err := r.service.Cut(tt.call(r), cutValues)
	requireKind(t, guest.AsError(err), tt.want)
	requireEqual(t, len(r.host.Operations.Started()), 0)
}

func TestCutPlacesTheFolderUnderTheThreadsOwnedFolder(t *testing.T) {
	r := newRig(t)
	key, path := r.queue()
	call := r.call()
	call.FolderKey = "user-folder"
	call.OwnedFolder = r.repoKey()
	if _, err := r.service.Cut(call, cutValues); err != nil {
		t.Fatalf("Cut: %v", err)
	}
	folder, found := r.folder(key)
	if !found {
		t.Fatalf("no folder %s", key)
	}
	requireEqual(t, *folder.Spec.Parent, r.repoKey())
	requireEqual(t, *folder.Spec.ForThread, threadID)
	requireEqual(t, *folder.Spec.Path, path)
	requireEqual(t, folder.Spec.State.Phase, fakefolder.PhaseReady)
	requireEqual(t, folder.Spec.Style.Label, cutBranch)
	requireEqual(t, folder.Spec.Style.Font, "text")
	requireEqual(t, folder.Spec.Style.TitleFrom, "thread")
}

func TestBecomingNoticeCarriesTheBranchAndTurn(t *testing.T) {
	r := newRig(t)
	if _, err := r.service.BranchOut(r.call(), `{"name":"feat"}`); err != nil {
		t.Fatalf("BranchOut: %v", err)
	}
	notice := r.notice()
	requireEqual(t, notice.Text, "Becoming a branch after this turn")
	requireEqual(t, *notice.TurnID, turnID)
	requireEqual(t, notice.Action == nil, true)
	requireEqual(t, notice.Params[0].Key, "branch")
	requireEqual(t, notice.Params[0].Value, cutBranch)
}

func TestArrivedNoticeNamesTheBranchAndPath(t *testing.T) {
	r := newRig(t)
	_, path := r.queue()
	if _, err := r.service.Cut(r.call(), cutValues); err != nil {
		t.Fatalf("Cut: %v", err)
	}
	notice := r.notice()
	requireEqual(t, notice.Text, "Now on branch feat — working in "+path)
	requireEqual(t, *notice.TurnID, turnID)
	requireEqual(t, notice.Action == nil, true)
}

func TestFailedNoticeOffersRetryWithTheBranch(t *testing.T) {
	r := newRig(t)
	r.queue()
	r.repo.Git("branch", cutBranch)
	_, err := r.service.Cut(r.call(), cutValues)
	requireKind(t, err, guest.KindFailed)
	notice := r.notice()
	if !strings.HasPrefix(notice.Text, "Making a branch failed: ") {
		t.Fatalf("notice = %q", notice.Text)
	}
	requireEqual(t, *notice.Action, retryAction)
	requireEqual(t, notice.Params[0].Value, cutBranch)
	requireEqual(t, *notice.TurnID, turnID)
}

func TestCancelledNoticeHasNoRetry(t *testing.T) {
	r := newRig(t)
	if _, err := r.service.BranchOut(r.call(), `{"name":"feat"}`); err != nil {
		t.Fatalf("BranchOut: %v", err)
	}
	delete(r.threads.pending, threadID)
	if err := r.service.Changed(r.call(), guest.Event{}); err != nil {
		t.Fatalf("Changed: %v", err)
	}
	notice := r.notice()
	requireEqual(t, notice.Text, "Branch cancelled")
	requireEqual(t, notice.Action == nil, true)
	requireEqual(t, *notice.TurnID, turnID)
}

func TestNamesAreTrimmed(t *testing.T) {
	r := newRig(t)
	if _, err := r.service.BranchOut(r.call(), `{"name":"  fix-login "}`); err != nil {
		t.Fatalf("BranchOut: %v", err)
	}
	r.requireQueued("fix-login")
}

func TestMalformedArgumentsAreInvalid(t *testing.T) {
	tests := []string{`{"name":`, `[]`, `{"name":3}`}
	for _, args := range tests {
		t.Run(args, func(t *testing.T) {
			r := newRig(t)
			_, err := r.service.BranchOut(r.call(), args)
			requireKind(t, err, guest.KindInvalid)
			r.requireNothingQueued()
		})
	}
}

func TestSetBranchNameNeedsAName(t *testing.T) {
	tests := []string{``, `{}`, `{"name":"  "}`, `{`}
	for _, args := range tests {
		t.Run(args, func(t *testing.T) {
			r := newRig(t)
			key, _ := r.worktree()
			_, err := r.service.SetBranchName(r.callAt(key), args)
			requireKind(t, err, guest.KindInvalid)
		})
	}
}

func TestNameCodec(t *testing.T) {
	name, err := branchout.DecodeName(`{"name":"  fix-login "}`)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	requireEqual(t, name, "fix-login")
	for _, raw := range []string{`{"name":`, `[]`, `{"name":3}`} {
		_, err = branchout.DecodeName(raw)
		requireKind(t, err, guest.KindInvalid)
	}
}
