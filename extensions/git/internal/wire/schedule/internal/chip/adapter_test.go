package chip_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/mergescript"

	site "github.com/char2cs/crowbar/extensions/git/internal/lock/site"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate"
	domaintarget "github.com/char2cs/crowbar/extensions/git/internal/decorate/target"
	domainview "github.com/char2cs/crowbar/extensions/git/internal/decorate/view"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	style "github.com/char2cs/crowbar/extensions/git/internal/host/folder/style"
	state "github.com/char2cs/crowbar/extensions/git/internal/host/thread/state"
	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	veto "github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
	badge "github.com/char2cs/crowbar/extensions/git/internal/schedule/badge"
	port "github.com/char2cs/crowbar/extensions/git/internal/schedule/port"
	pr "github.com/char2cs/crowbar/extensions/git/internal/schedule/pr"
	schedulerow "github.com/char2cs/crowbar/extensions/git/internal/schedule/row"
	"github.com/char2cs/crowbar/extensions/git/internal/status"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/schedule"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
	worktreeport "github.com/char2cs/crowbar/extensions/git/internal/worktree/port"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	domainfolder "github.com/char2cs/crowbar/extensions/git/tests/fake/folder"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/process"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/setting"
	domainthread "github.com/char2cs/crowbar/extensions/git/tests/fake/thread"
	domainviewx "github.com/char2cs/crowbar/extensions/git/tests/fake/view"
)

func TestChipsSetPlacesTheRouteChipOnTheGivenThreads(t *testing.T) {
	r := newRig(t)
	key, _ := r.addBranch(r.repoKey())
	r.seedThread(key)
	if err := r.deps().Chips.Set(spaceID, key, []string{threadID}); err != nil {
		t.Fatalf("Set: %v", err)
	}
	chips := r.chips()
	requireEqual(t, len(chips), 1)
	requireEqual(t, chips[0].Segments[0].Text, "repo/main/feat")
}

func TestChipsSetShowsTheForgePullAndTheDiffCounts(t *testing.T) {
	r := newRig(t)
	key, path := r.addBranch(r.repoKey())
	r.seedThread(key)
	if err := os.WriteFile(filepath.Join(path, "a.txt"), []byte("changed\nmore\n"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	r.forge.pulls[featBranch] = &pr.PullRequest{Status: "closed", Base: mainBranch}
	if err := r.deps().Chips.Set(spaceID, key, []string{threadID}); err != nil {
		t.Fatalf("Set: %v", err)
	}
	requireEqual(t, r.reviewIcon(), "git-fork")
	requireEqual(t, r.chips()[1].Segments[0].Text, "+2")
}

func TestChipsSetIgnoresAForgeFailureAndAnUnplacedFolder(t *testing.T) {
	r := newRig(t)
	key, _ := r.addBranch(r.repoKey())
	r.seedThread(key)
	r.forge.err = errors.New("offline")
	if err := r.deps().Chips.Set(spaceID, key, []string{threadID}); err != nil {
		t.Fatalf("Set: %v", err)
	}
	requireEqual(t, len(r.chips()), 1)
	if err := r.deps().Chips.Set(spaceID, "user:none", []string{threadID}); err != nil {
		t.Fatalf("Set on an unowned folder: %v", err)
	}
}

type pullCase struct {
	pull pr.Pull
	want string
}

func (tc pullCase) run(
	r *rig,
	key string,
) func(t *testing.T) {
	return func(t *testing.T) {
		if err := r.deps().Chips.Pull(spaceID, key, tc.pull); err != nil {
			t.Fatalf("Pull: %v", err)
		}
		requireEqual(t, r.reviewIcon(), tc.want)
	}
}

func TestChipsPullPushesTheStateToEveryThreadUnderTheFolder(t *testing.T) {
	r := newRig(t)
	key, _ := r.addBranch(r.repoKey())
	r.seed("user:1", key, "/u1", "")
	r.host.Threads.Seed(domainthread.Info{ID: threadID, SpaceID: spaceID}, "user:1")
	cases := []pullCase{
		{pr.PullOpen, "git-pull-request"},
		{pr.PullMerged, "git-merge"},
		{pr.PullClosed, "git-fork"},
	}
	for _, tc := range cases {
		t.Run(string(tc.pull), tc.run(r, key))
	}
}

func TestChipsPullReportsHostFailures(t *testing.T) {
	r := newRig(t)
	key, _ := r.addBranch(r.repoKey())
	r.seedThread(key)
	for _, call := range []fault.CallName{fault.CallFoldersList, fault.CallThreadsList, fault.CallDecorationsSet} {
		r.host.Faults.Inject(call, fault.NewError(fault.KindFailed, "boom"), 1)
		if err := r.deps().Chips.Pull(spaceID, key, pr.PullOpen); err == nil {
			t.Fatalf("Pull ignored a %s failure", call)
		}
	}
	r.host.Faults.Inject(fault.CallFoldersList, fault.NewError(fault.KindFailed, "boom"), 1)
	if err := r.deps().Chips.Set(spaceID, key, nil); err == nil {
		t.Fatal("Set ignored a folder listing failure")
	}
}

func TestChipsPullReportsAStatusFailure(t *testing.T) {
	r := newRig(t)
	key, path := r.addBranch(r.repoKey())
	r.repo.Git("worktree", "remove", "--force", path)
	if err := r.deps().Chips.Pull(spaceID, key, pr.PullOpen); err == nil {
		t.Fatal("Pull ignored a status failure")
	}
}

func TestChipsReleaseClearsTheThreadsChips(t *testing.T) {
	r := newRig(t)
	key, _ := r.addBranch(r.repoKey())
	r.seedThread(key)
	if err := r.deps().Chips.Set(spaceID, key, []string{threadID}); err != nil {
		t.Fatalf("Set: %v", err)
	}
	if err := r.deps().Chips.Release(threadID); err != nil {
		t.Fatalf("Release: %v", err)
	}
	requireEqual(t, len(r.chips()), 0)
}

const (
	spaceID    = "space-1"
	threadID   = "thread-1"
	reviewChip = "thread-header.chips"
	mainBranch = "main"
	featBranch = "feat"
)

type rig struct {
	t      *testing.T
	repo   *fake.Repo
	host   *fake.Host
	git    gitRunner
	forge  *scriptedForge
	locks  scriptedLock
	log    *scriptedLog
	marked scriptedMarked
	ports  wire.Ports
}

func newRig(t *testing.T) (r *rig) {
	t.Helper()
	repo := fake.NewRepo(t)
	h := fake.NewHost(t.TempDir())
	git := gitRunner{runner: repo.Process()}
	log := &scriptedLog{}
	r = &rig{
		t:      t,
		repo:   repo,
		host:   h,
		git:    git,
		forge:  &scriptedForge{pulls: map[string]*pr.PullRequest{}},
		locks:  scriptedLock{refused: map[string]bool{}},
		log:    log,
		marked: scriptedMarked{byFolder: map[string][]string{}},
	}
	service := decorate.New(decorate.Deps{Decorations: hostScreen{host: h}, Settings: setting.NewSettings(), Marked: r.marked})
	r.ports = wire.Ports{
		Folders:     hostFolders{host: h},
		Lister:      worktree.New(worktreeRunner{git: git}, r.log, func() []string { return nil }, fake.OwnedWorktrees(), fake.DiskPaths{}),
		Threads:     hostThreads{host: h},
		Forge:       r.forge,
		Runner:      cliRunner{git: git},
		Statuses:    status.New(git, mergescript.NewRecorder()),
		Decorating:  service,
		Decorations: hostScheduleScreen{host: h},
		Marked:      r.marked,
		Storage:     &scriptedStorage{},
		Logger:      log,
	}
	origin := filepath.Join(t.TempDir(), "origin.git")
	repo.Git("init", "--bare", "--quiet", "--initial-branch="+mainBranch, origin)
	repo.Git("remote", "add", "origin", origin)
	repo.Git("push", "--quiet", "origin", mainBranch)
	r.seed(owner.RepoKey(repo.Dir()), "", repo.Dir(), "repo")
	return r
}

func (r *rig) deps() port.Deps {
	r.ports.Locks = r.locks
	return wire.NewDeps(r.ports)
}

func (r *rig) repoKey() string {
	return owner.RepoKey(r.repo.Dir())
}

func (r *rig) seed(
	key string,
	parent string,
	path string,
	label string,
) {
	r.t.Helper()
	item := domainfolder.Spec{
		SpaceID: spaceID,
		Key:     key,
		Path:    &path,
		Style:   domainfolder.Style{Label: label},
		State:   domainfolder.State{Phase: domainfolder.PhaseReady},
	}
	if parent != "" {
		item.Parent = &parent
	}
	if _, err := r.host.Folders.Upsert(item, nil); err != nil {
		r.t.Fatalf("seed %s: %v", key, err)
	}
}

func (r *rig) addBranch(parent string) (
	key string,
	path string,
) {
	r.t.Helper()
	path = filepath.Join(r.t.TempDir(), featBranch)
	r.repo.Git("worktree", "add", "--quiet", path, "-b", featBranch)
	r.repo.Git("-C", path, "commit", "--quiet", "--allow-empty", "-m", featBranch)
	r.repo.Git("-C", path, "push", "--quiet", "-u", "origin", featBranch)
	key = owner.WorktreeKey(r.repo.Dir(), path)
	r.seed(key, parent, path, featBranch)
	return key, path
}

func (r *rig) seedThread(folderKey string) {
	r.t.Helper()
	r.host.Threads.Seed(domainthread.Info{ID: threadID, SpaceID: spaceID, State: "idle"}, folderKey)
}

func (r *rig) chips() (shown []decoration.Chip) {
	r.t.Helper()
	for _, item := range r.host.Decorations.Get(domainviewx.Target{Kind: domainviewx.TargetThread, ID: threadID}, reviewChip) {
		shown = append(shown, *item.Chip)
	}
	return shown
}

func (r *rig) reviewIcon() string {
	r.t.Helper()
	for _, chip := range r.chips() {
		if chip.Action != nil && chip.Icon != nil {
			return *chip.Icon
		}
	}
	return ""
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
			Style:   style.Style{Label: item.Style.Label, Icon: item.Style.Icon},
			State:   spec.State{Phase: spec.Phase(item.State.Phase), Detail: item.State.Detail},
		},
	}
}

type hostScreen struct {
	host *fake.Host
}

func (s hostScreen) Set(
	target domaintarget.Target,
	surface string,
	items []domainview.Decoration,
) error {
	var shown []decoration.Decoration
	for _, item := range items {
		if item.Chip != nil {
			shown = append(shown, decoration.Decoration{Chip: chipOf(*item.Chip)})
		}
	}
	return s.host.Decorations.Set(fakeTargetOf(target.Kind, target.ID, target.Path), surface, shown)
}

func (s hostScreen) Clear(
	target domaintarget.Target,
	surface string,
) error {
	return s.host.Decorations.Clear(fakeTargetOf(target.Kind, target.ID, target.Path), surface)
}

func chipOf(chip domainview.Chip) (shown *decoration.Chip) {
	shown = &decoration.Chip{Icon: chip.Icon, Tooltip: chip.Tooltip, Action: chip.Action}
	for _, segment := range chip.Segments {
		shown.Segments = append(shown.Segments, domainviewx.Segment{Text: segment.Text, Tone: string(segment.Tone), Mono: segment.Mono})
	}
	return shown
}

func fakeTargetOf[K ~string](
	kind K,
	id string,
	path string,
) domainviewx.Target {
	return domainviewx.Target{Kind: domainviewx.TargetKind(kind), ID: id, Path: path}
}

type hostScheduleScreen struct {
	host *fake.Host
}

func (s hostScheduleScreen) Get(
	target schedulerow.Target,
	surface string,
) (items []badge.Decoration) {
	for _, shown := range s.host.Decorations.Get(fakeTargetOf(target.Kind, target.ID, target.Path), surface) {
		if shown.Chip != nil {
			items = append(items, badge.Decoration{Chip: &pr.Chip{Icon: shown.Chip.Icon, Action: shown.Chip.Action}})
		}
	}
	return items
}

func (s hostScheduleScreen) Clear(
	target schedulerow.Target,
	surface string,
) error {
	return s.host.Decorations.Clear(fakeTargetOf(target.Kind, target.ID, target.Path), surface)
}

type hostThreads struct {
	host *fake.Host
}

func (h hostThreads) List(folder string) (
	listed []state.Thread,
	err error,
) {
	infos, err := h.host.Threads.List(folder)
	for _, info := range infos {
		listed = append(listed, state.Thread{ID: info.ID, SpaceID: info.SpaceID, FolderID: info.FolderID})
	}
	return listed, err
}

func (h hostThreads) Get(id string) (
	found state.Thread,
	err error,
) {
	info, err := h.host.Threads.Get(id)
	return state.Thread{ID: info.ID, SpaceID: info.SpaceID, FolderID: info.FolderID}, err
}

type scriptedForge struct {
	pulls map[string]*pr.PullRequest
	err   error
}

func (f *scriptedForge) PollOnView(
	_ string,
	branch string,
) (
	pull *pr.PullRequest,
	protected bool,
	err error,
) {
	return f.pulls[branch], false, f.err
}

type scriptedLock struct {
	refused map[string]bool
	failure error
}

func (c scriptedLock) Check(
	ownerKey string,
	operation scope.Operation,
) error {
	if c.failure != nil {
		return c.failure
	}
	if c.refused[ownerKey] {
		return veto.RefusedError{Operation: operation, Reason: "locked"}
	}
	return nil
}

type scriptedLog struct {
	debugged []string
	warned   []string
}

func (l *scriptedLog) Debug(message string) {
	l.debugged = append(l.debugged, message)
}

func (l *scriptedLog) Warn(message string) {
	l.warned = append(l.warned, message)
}

type scriptedMarked struct {
	byFolder map[string][]string
}

func (m scriptedMarked) Badged(folder string) (
	paths []string,
	err error,
) {
	return m.byFolder[folder], nil
}

func (m scriptedMarked) Record(
	folder string,
	paths []string,
) error {
	m.byFolder[folder] = paths
	return nil
}

type scriptedStorage struct {
	deleted []string
}

func (s *scriptedStorage) List(string) (
	keys []string,
	err error,
) {
	return nil, nil
}

func (s *scriptedStorage) Delete(key string) error {
	s.deleted = append(s.deleted, key)
	return nil
}

type gitRunner struct {
	runner *process.Exec
}

func (g gitRunner) Run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	child, err := g.runner.Run(process.Command{Template: "git", Args: args, Cwd: dir})
	if err != nil {
		return cli.Result{}, err
	}
	stdout, stderr := child.Output()
	exit, err := child.Wait()
	return cli.Result{Stdout: string(stdout), Stderr: string(stderr), ExitCode: int(exit)}, err
}

type cliRunner struct {
	git gitRunner
}

func (r cliRunner) Run(req cli.Request) (
	result cli.Result,
	err error,
) {
	return r.git.Run(req.Cwd, req.Args...)
}

type worktreeRunner struct {
	git gitRunner
}

func (r worktreeRunner) Run(req worktreeport.Request) (
	result worktreeport.Result,
	err error,
) {
	out, err := r.git.Run(req.Cwd, req.Args...)
	return worktreeport.Result{Stdout: out.Stdout, Stderr: out.Stderr, ExitCode: out.ExitCode}, err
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

func (c scriptedLock) SyncProtected(site.Folder) error {
	return c.failure
}

func (fed gitRunner) Feed(
	dir string,
	_ []byte,
	args ...string,
) (
	cli.Result,
	error,
) {
	return fed.Run(dir, args...)
}
