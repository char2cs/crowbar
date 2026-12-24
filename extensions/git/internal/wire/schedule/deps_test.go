package schedule_test

import (
	"path/filepath"
	"slices"
	"strings"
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
	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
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

func TestForgePollTimerPutsTheOpenPullOnTheThreadsChips(t *testing.T) {
	r := newRig(t)
	key, _ := r.addBranch(featBranch, r.repoKey())
	r.seedThread(key)
	r.forge.pulls[featBranch] = &pr.PullRequest{Status: "open", Base: mainBranch}
	if err := r.service().Timer(spaceID, schedule.TimerForgePoll); err != nil {
		t.Fatalf("Timer: %v", err)
	}
	requireEqual(t, len(r.chips()), 2)
	requireEqual(t, r.reviewIcon(), "git-pull-request")
}

func TestForgePollTimerAdoptsTheBaseBranchAsParent(t *testing.T) {
	r := newRig(t)
	baseKey, _ := r.addBranch(featBranch, r.repoKey())
	childKey, _ := r.addBranch("child", r.repoKey())
	r.forge.pulls["child"] = &pr.PullRequest{Status: "open", Base: featBranch}
	if err := r.service().Timer(spaceID, schedule.TimerForgePoll); err != nil {
		t.Fatalf("Timer: %v", err)
	}
	moved, _ := r.host.Folders.Find(spaceID, childKey)
	requireEqual(t, *moved.Spec.Parent, baseKey)
}

func TestPRSweepTimerRepollsFoldersWhoseChipShowsAnOpenPull(t *testing.T) {
	r := newRig(t)
	key, _ := r.addBranch(featBranch, r.repoKey())
	r.seedThread(key)
	r.forge.pulls[featBranch] = &pr.PullRequest{Status: "open", Base: mainBranch}
	service := r.service()
	if err := service.Timer(spaceID, schedule.TimerForgePoll); err != nil {
		t.Fatalf("poll: %v", err)
	}
	r.forge.pulls[featBranch] = &pr.PullRequest{Status: "merged", Base: mainBranch}
	if err := service.Timer(spaceID, schedule.TimerPRSweep); err != nil {
		t.Fatalf("sweep: %v", err)
	}
	requireEqual(t, r.reviewIcon(), "git-merge")
}

func TestOriginSyncTimerFetchesTheBranchOfEachRootWorktree(t *testing.T) {
	r := newRig(t)
	_, path := r.addBranch(featBranch, r.repoKey())
	r.repo.Git("-C", path, "commit", "--quiet", "--allow-empty", "-m", "ahead")
	r.repo.Git("-C", path, "push", "--quiet", "origin", featBranch)
	r.repo.Git("-C", path, "update-ref", "-d", "refs/remotes/origin/"+featBranch)
	if err := r.service().Timer(spaceID, schedule.TimerOriginSync); err != nil {
		t.Fatalf("Timer: %v", err)
	}
	requireEqual(t, r.repo.Git("-C", path, "rev-parse", "origin/"+featBranch), r.repo.Git("-C", path, "rev-parse", "HEAD"))
	requireEqual(t, slices.ContainsFunc(r.repo.Process().Commands(), func(command process.Command) bool {
		return strings.Join(command.Args, " ") == "fetch origin "+featBranch
	}), true)
}

func TestSpaceOpenedFastForwardsAnIdleLockedRoot(t *testing.T) {
	r := newRig(t)
	key, path := r.addBranch(featBranch, r.repoKey())
	r.locks.refused[key] = true
	r.repo.Git("-C", path, "commit", "--quiet", "--allow-empty", "-m", "ahead")
	r.repo.Git("-C", path, "push", "--quiet", "origin", featBranch)
	ahead := r.repo.Git("-C", path, "rev-parse", "HEAD")
	r.repo.Git("-C", path, "reset", "--quiet", "--hard", "HEAD~1")
	if err := r.service().SpaceOpened(spaceID); err != nil {
		t.Fatalf("SpaceOpened: %v", err)
	}
	requireEqual(t, r.repo.Git("-C", path, "rev-parse", "HEAD"), ahead)
}

func TestUnknownTimerIsRefused(t *testing.T) {
	if err := newRig(t).service().Timer(spaceID, "nope"); err == nil {
		t.Fatal("an unknown timer succeeded")
	}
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

func (r *rig) service() schedule.Service {
	return schedule.New(r.deps())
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

func (r *rig) addBranch(
	name string,
	parent string,
) (
	key string,
	path string,
) {
	r.t.Helper()
	path = filepath.Join(r.t.TempDir(), name)
	r.repo.Git("worktree", "add", "--quiet", path, "-b", name)
	r.repo.Git("-C", path, "commit", "--quiet", "--allow-empty", "-m", name)
	r.repo.Git("-C", path, "push", "--quiet", "-u", "origin", name)
	key = owner.WorktreeKey(r.repo.Dir(), path)
	r.seed(key, parent, path, name)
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
