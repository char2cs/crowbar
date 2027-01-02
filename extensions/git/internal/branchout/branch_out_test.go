package branchout_test

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/branchout"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	fakefolder "github.com/char2cs/crowbar/extensions/git/tests/fake/folder"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/operation"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/thread"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/turn"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/view"
)

const (
	namedText = `Scheduled: when this turn ends, this conversation continues on a new branch "fix-login".`
	generated = "Scheduled: when this turn ends, this conversation continues on a new branch with a " +
		"generated name. Rename it with set_branch_name to a short descriptive one."
)

type scheduling struct {
	name     string
	args     string
	branch   string
	wantText string
}

func TestBranchOutSchedulesTheCut(t *testing.T) {
	tests := []scheduling{
		{name: "named", args: `{"name":"fix-login"}`, branch: "fix-login", wantText: namedText},
		{name: "generated", args: `{}`, branch: "chat-aaaa1111", wantText: generated},
		{name: "no arguments at all", args: "", branch: "chat-aaaa1111", wantText: generated},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireScheduled(t, tt)
		})
	}
}

func requireScheduled(
	t *testing.T,
	tt scheduling,
) {
	t.Helper()
	r := newRig(t)
	outcome, err := r.service.BranchOut(r.call(), tt.args)
	if err != nil {
		t.Fatalf("BranchOut: %v", err)
	}
	requireEqual(t, outcome.Result.Text, tt.wantText)
	requireEqual(t, outcome.Result.IsError, false)
	r.requireQueued(tt.branch)
}

const exhaustedNames = 20

func TestBranchOutFromABranchRowThatGotItsOwnFolder(t *testing.T) {
	r := newRig(t)
	key, _ := r.placedBranch()
	if _, err := r.service.BranchOut(r.callAt(key), `{"name":"fix-login"}`); err != nil {
		t.Fatalf("BranchOut: %v", err)
	}
	r.requireQueued("fix-login")
}

func TestGeneratedNamesSkipTakenBranches(t *testing.T) {
	r := newRig(t)
	r.repo.Git("branch", "chat-aaaa1111")
	r.repo.Git("branch", "team/chat-bbbb2222")
	r.names.queue = []string{"aaaa1111", "bbbb2222", "cccc3333"}
	if _, err := r.service.BranchOut(r.call(), `{}`); err != nil {
		t.Fatalf("BranchOut: %v", err)
	}
	r.requireQueued("chat-cccc3333")
}

func TestGeneratedNamesGiveUpWhenEveryCandidateIsTaken(t *testing.T) {
	r := newRig(t)
	r.repo.Git("branch", "chat-same")
	r.names.queue = slices.Repeat([]string{"same"}, exhaustedNames)
	_, err := r.service.BranchOut(r.call(), `{}`)
	requireKind(t, err, problem.KindFailed)
	r.requireNothingQueued()
}

func TestGeneratedNamesReportBranchListFailures(t *testing.T) {
	r := newRig(t)
	r.git.failure = errors.New("no process")
	if _, err := r.service.BranchOut(r.call(), `{}`); err == nil {
		t.Fatal("BranchOut should report the failure")
	}
}

func TestSlashesInBranchNamesBecomeDashesInPathHints(t *testing.T) {
	r := newRig(t)
	if _, err := r.service.BranchOut(r.call(), `{"name":"feat/login"}`); err != nil {
		t.Fatalf("BranchOut: %v", err)
	}
	r.requireQueued("feat/login")
}

const (
	notInRepository = "this thread is not in a repository"
	ownsBranch      = "This conversation already has its own branch; rename it with set_branch_name instead"
)

type refusal struct {
	name      string
	folderKey func(r *rig) string
	setup     func(r *rig)
	want      string
}

func TestScheduleRefusals(t *testing.T) {
	tests := []refusal{
		{
			name:      "outside a repository",
			folderKey: func(_ *rig) string { return "folder-1" },
			want:      notInRepository,
		},
		{
			name:      "a branch with no worktree yet",
			folderKey: func(r *rig) string { return r.repoKey() + branchMark + "feat" },
			want:      notInRepository,
		},
		{
			name:      "a branch whose path is empty",
			folderKey: func(r *rig) string { return r.repoKey() + branchMark + "feat" },
			setup:     (*rig).drawBranchWithEmptyPath,
			want:      notInRepository,
		},
		{
			name:      "outside several repositories",
			folderKey: func(_ *rig) string { return "" },
			setup:     (*rig).drawTwoRepositories,
			want:      "this space has several: app, web.",
		},
		{
			name:  "a thread that already owns a folder",
			setup: (*rig).drawThreadAsFolder,
			want:  ownsBranch,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireRefused(t, tt)
		})
	}
}

func requireRefused(
	t *testing.T,
	tt refusal,
) {
	t.Helper()
	r := newRig(t)
	call := r.call()
	if tt.folderKey != nil {
		call = r.callAt(tt.folderKey(r))
	}
	if tt.setup != nil {
		tt.setup(r)
	}
	_, err := r.service.BranchOut(call, `{"name":"x"}`)
	requireKind(t, err, problem.KindRefused)
	if !strings.Contains(err.Error(), tt.want) {
		t.Fatalf("err = %v, want %q", err, tt.want)
	}
	r.requireNothingQueued()
}

type outsideCase struct {
	name string
	call func(r *rig) invocation.Call
}

func (tt outsideCase) run(t *testing.T) {
	r := newRig(t)
	r.drawRepository()
	if _, err := r.service.BranchOut(tt.call(r), `{"name":"feat"}`); err != nil {
		t.Fatalf("BranchOut: %v", err)
	}
	r.requireQueuedFromOutside("feat")
	requireEqual(t, r.notice().Params[1].Value, r.repoKey())
}

func TestBranchOutFromOutsideUsesTheOnlyRepository(t *testing.T) {
	tests := []outsideCase{
		{name: "in a plain folder", call: (*rig).outside},
		{name: "on a branch with no worktree yet", call: func(r *rig) invocation.Call { return r.callAt(r.repoKey() + branchMark + "main") }},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func TestScheduleRepeatWhilePendingAllocatesNothing(t *testing.T) {
	r := newRig(t)
	if _, err := r.service.BranchOut(r.call(), `{"name":"fix-login"}`); err != nil {
		t.Fatalf("first call: %v", err)
	}
	outcome, err := r.service.BranchOut(r.call(), `{"name":"fix-login"}`)
	if err != nil {
		t.Fatalf("repeat: %v", err)
	}
	requireEqual(t, outcome.Result.Text, namedText)
	requireEqual(t, len(r.host.Threads.Moves()), 1)
	requireEqual(t, len(r.host.Folders.Allocations()), 1)
}

func TestScheduleRetryWhilePendingQueuesNothing(t *testing.T) {
	r := newRig(t)
	r.queue()
	if _, err := r.service.Retry(r.call(), cutValues); err != nil {
		t.Fatalf("Retry: %v", err)
	}
	r.requireNothingQueued()
}

func TestScheduleReportsFailures(t *testing.T) {
	tests := []fault.CallName{
		fault.CallFoldersAllocate,
		fault.CallThreadsMove,
		fault.CallDecorationsSet,
		fault.CallThreadsGet,
		fault.CallFoldersList,
	}
	for _, failure := range tests {
		t.Run(string(failure), func(t *testing.T) {
			r := newRig(t)
			r.fail(failure)
			_, err := r.service.BranchOut(r.call(), `{"name":"x"}`)
			requireKind(t, problem.AsError(err), problem.KindFailed)
		})
	}
}

func TestScheduleNeedsAThread(t *testing.T) {
	r := newRig(t)
	call := r.call()
	call.ThreadID = ""
	_, err := r.service.BranchOut(call, `{}`)
	requireKind(t, err, problem.KindInvalid)
}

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
	outsideFolder = "/work/notes"
	otherRoot     = "/work/web"
)

type rig struct {
	t         *testing.T
	repo      *fake.Repo
	host      *fake.Host
	threads   *hostThreads
	git       *execGit
	worktrees *gitWorktrees
	origins   *fixedOrigins
	changes   *countedChanges
	names     *sequenceNames
	locks     lockSet
	chips     *recordingChips
	log       *recorder
	service   branchout.Service
}

func newRig(t *testing.T) (r *rig) {
	t.Helper()
	repo := fake.NewRepo(t)
	host := fake.NewHost(t.TempDir())
	git := &execGit{exec: repo.Process()}
	turnInfo := turn.Info{ID: turnID}
	host.Threads.Seed(thread.Info{ID: threadID, SpaceID: spaceID, State: "idle", LastTurn: &turnInfo}, "")
	r = &rig{
		t:         t,
		repo:      repo,
		host:      host,
		threads:   &hostThreads{host: host, pending: map[string]string{}, failed: map[string]string{}},
		git:       git,
		worktrees: &gitWorktrees{git: git},
		origins:   &fixedOrigins{},
		changes:   &countedChanges{},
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
		Origins:    r.origins,
		Changes:    r.changes,
		Operations: hostOperations{host: host},
		Names:      r.names,
		Locks:      r.locks,
		Chips:      r.chips,
		Logger:     r.log,
	})
	return r
}

func (r *rig) drawRepository() {
	r.t.Helper()
	r.drawRepositoryAt(r.repo.Dir(), "app")
}

func (r *rig) drawOtherRepository() {
	r.t.Helper()
	r.drawRepositoryAt(otherRoot, "web")
}

func (r *rig) drawTwoRepositories() {
	r.t.Helper()
	r.drawRepository()
	r.drawOtherRepository()
}

func (r *rig) drawRepositoryAt(
	root string,
	label string,
) {
	r.t.Helper()
	spec := fakefolder.Spec{
		SpaceID: spaceID,
		Key:     repoPrefix + root,
		Path:    &root,
		Style:   fakefolder.Style{Font: "text", Label: label, TitleFrom: "label"},
		State:   fakefolder.State{Phase: fakefolder.PhaseReady},
	}
	if _, err := r.host.Folders.Upsert(spec, nil); err != nil {
		r.t.Fatalf("seed: %v", err)
	}
}

func (r *rig) outside() invocation.Call {
	call := r.callAt("")
	call.CWD = outsideFolder
	return call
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
	spec := fakefolder.Spec{
		SpaceID: spaceID,
		Key:     key,
		Path:    &path,
		Style:   fakefolder.Style{Font: "text", Label: oldBranch, TitleFrom: "thread"},
		State:   fakefolder.State{Phase: fakefolder.PhaseReady},
	}
	if _, err := r.host.Folders.Upsert(spec, nil); err != nil {
		r.t.Fatalf("seed: %v", err)
	}
	return key, path
}

func (r *rig) placedBranch() (
	key string,
	path string,
) {
	r.t.Helper()
	worktreeKey, path := r.worktree()
	stored, _ := r.folder(worktreeKey)
	if err := r.host.Folders.Remove(spaceID, worktreeKey); err != nil {
		r.t.Fatalf("remove: %v", err)
	}
	stored.Spec.Key = r.repoKey() + branchMark + oldBranch
	if _, err := r.host.Folders.Upsert(stored.Spec, nil); err != nil {
		r.t.Fatalf("seed: %v", err)
	}
	return stored.Spec.Key, path
}

func (r *rig) drawBranchWithEmptyPath() {
	r.t.Helper()
	empty := ""
	spec := fakefolder.Spec{SpaceID: spaceID, Key: r.repoKey() + branchMark + "feat", Path: &empty}
	if _, err := r.host.Folders.Upsert(spec, nil); err != nil {
		r.t.Fatalf("seed: %v", err)
	}
}

func (r *rig) drawThreadAsFolder() {
	r.t.Helper()
	branchThread := threadID
	spec := fakefolder.Spec{SpaceID: spaceID, Key: r.repoKey(), ForThread: &branchThread}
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

func (r *rig) requireQueuedFromOutside(branch string) {
	r.t.Helper()
	moves := r.host.Threads.Moves()
	allocations := r.host.Folders.Allocations()
	if len(moves) != 1 || len(allocations) != 1 {
		r.t.Fatalf("moves = %+v, allocations = %+v, want one each", moves, allocations)
	}
	requireEqual(r.t, moves[0].Folder, r.repoKey()+worktreeMark+allocations[0].Path)
	requireEqual(r.t, *moves[0].Prepare, cutAction)
	requireEqual(r.t, *moves[0].PrepareValues, r.outsideValues(branch))
}

func (r *rig) outsideValues(branch string) string {
	return `{"branch":"` + branch + `","repository":"` + r.repoKey() + `"}`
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
