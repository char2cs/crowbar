package schedule_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/target"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/view"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/process"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/thread"
	fakeview "github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	hostthread "github.com/char2cs/crowbar/extensions/git/internal/host/thread"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
	"github.com/char2cs/crowbar/extensions/git/internal/status"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/schedule"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

const (
	spaceID     = "space-1"
	threadID    = "thread-1"
	gitTemplate = "git"
	reviewChip  = "thread-header.chips"
	mainBranch  = "main"
	featBranch  = "feat"
)

type hostFolders struct {
	host *fake.Host
}

func (h hostFolders) List(space string) (
	folders []hostfolder.Folder,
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

func hostFolderOf(entry folder.Folder) hostfolder.Folder {
	spec := entry.Spec
	return hostfolder.Folder{
		ID:  entry.ID,
		Rev: entry.Rev,
		Spec: hostfolder.Spec{
			SpaceID: spec.SpaceID,
			Key:     spec.Key,
			Parent:  spec.Parent,
			Path:    spec.Path,
			Style:   hostfolder.Style{Label: spec.Style.Label, Icon: spec.Style.Icon},
			State:   hostfolder.State{Phase: hostfolder.Phase(spec.State.Phase), Detail: spec.State.Detail},
		},
	}
}

type hostThreads struct {
	host *fake.Host
}

func (h hostThreads) List(folder string) (
	listed []hostthread.Thread,
	err error,
) {
	infos, err := h.host.Threads.List(folder)
	for _, info := range infos {
		listed = append(listed, hostthread.Thread{ID: info.ID, SpaceID: info.SpaceID, FolderID: info.FolderID})
	}
	return listed, err
}

func (h hostThreads) Get(id string) (
	found hostthread.Thread,
	err error,
) {
	info, err := h.host.Threads.Get(id)
	return hostthread.Thread{ID: info.ID, SpaceID: info.SpaceID, FolderID: info.FolderID}, err
}

type execGit struct {
	exec *process.Exec
}

func (g execGit) Run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	child, err := g.exec.Run(process.Command{Template: gitTemplate, Args: args, Cwd: dir})
	if err != nil {
		return cli.Result{}, err
	}
	stdout, stderr := child.Output()
	exit, err := child.Wait()
	return cli.Result{Stdout: string(stdout), Stderr: string(stderr), ExitCode: int(exit)}, err
}

type execRunner struct {
	git execGit
}

func (r execRunner) Run(req cli.Request) (
	result cli.Result,
	err error,
) {
	return r.git.Run(req.Cwd, req.Args...)
}

type worktreeRunner struct {
	git execGit
}

func (r worktreeRunner) Run(req worktree.Request) (
	result worktree.Result,
	err error,
) {
	out, err := r.git.Run(req.Cwd, req.Args...)
	return worktree.Result{Stdout: out.Stdout, Stderr: out.Stderr, ExitCode: out.ExitCode}, err
}

type screen struct {
	host *fake.Host
}

func (s screen) Set(
	target target.Target,
	surface string,
	items []view.Decoration,
) error {
	var shown []decoration.Decoration
	for _, item := range items {
		if item.Chip != nil {
			shown = append(shown, decoration.Decoration{Chip: chipOf(*item.Chip)})
		}
	}
	return s.host.Decorations.Set(fakeTargetOf(target.Kind, target.ID, target.Path), surface, shown)
}

func (s screen) Clear(
	target target.Target,
	surface string,
) error {
	return s.host.Decorations.Clear(fakeTargetOf(target.Kind, target.ID, target.Path), surface)
}

func chipOf(chip view.Chip) (shown *decoration.Chip) {
	shown = &decoration.Chip{Icon: chip.Icon, Tooltip: chip.Tooltip, Action: chip.Action}
	for _, segment := range chip.Segments {
		shown.Segments = append(shown.Segments, fakeview.Segment{Text: segment.Text, Tone: string(segment.Tone), Mono: segment.Mono})
	}
	return shown
}

func fakeTargetOf[K ~string](
	kind K,
	id string,
	path string,
) fakeview.Target {
	return fakeview.Target{Kind: fakeview.TargetKind(kind), ID: id, Path: path}
}

type scheduleScreen struct {
	host *fake.Host
}

func (s scheduleScreen) Get(
	target schedule.Target,
	surface string,
) (items []schedule.Decoration) {
	for _, shown := range s.host.Decorations.Get(fakeTargetOf(target.Kind, target.ID, target.Path), surface) {
		if shown.Chip != nil {
			items = append(items, schedule.Decoration{Chip: &schedule.Chip{Icon: shown.Chip.Icon, Action: shown.Chip.Action}})
		}
	}
	return items
}

func (s scheduleScreen) Clear(
	target schedule.Target,
	surface string,
) error {
	return s.host.Decorations.Clear(fakeTargetOf(target.Kind, target.ID, target.Path), surface)
}

type noSettings struct{}

func (noSettings) Get(string) (
	value string,
	found bool,
) {
	return "", false
}

type markedPaths struct {
	byFolder map[string][]string
}

func (m markedPaths) Badged(folder string) (
	paths []string,
	err error,
) {
	return m.byFolder[folder], nil
}

func (m markedPaths) Record(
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

type scriptedForge struct {
	pulls map[string]*schedule.PullRequest
	err   error
}

func (f *scriptedForge) PollOnView(
	_ string,
	branch string,
) (
	pull *schedule.PullRequest,
	err error,
) {
	return f.pulls[branch], f.err
}

type lockChecker struct {
	refused map[string]bool
	failure error
}

func (c lockChecker) Check(
	owner string,
	operation lock.Operation,
) error {
	if c.failure != nil {
		return c.failure
	}
	if c.refused[owner] {
		return lock.RefusedError{Operation: operation, Reason: "locked"}
	}
	return nil
}

type logLines struct {
	debug []string
	warn  []string
}

func (l *logLines) Debug(message string) {
	l.debug = append(l.debug, message)
}

func (l *logLines) Warn(message string) {
	l.warn = append(l.warn, message)
}

type rig struct {
	t      *testing.T
	repo   *fake.Repo
	host   *fake.Host
	git    execGit
	forge  *scriptedForge
	locks  lockChecker
	log    *logLines
	marked markedPaths
	ports  wire.Ports
}

func newRig(t *testing.T) (r *rig) {
	t.Helper()
	repo := fake.NewRepo(t)
	host := fake.NewHost(t.TempDir())
	git := execGit{exec: repo.Process()}
	log := &logLines{}
	r = &rig{
		t:      t,
		repo:   repo,
		host:   host,
		git:    git,
		forge:  &scriptedForge{pulls: map[string]*schedule.PullRequest{}},
		locks:  lockChecker{refused: map[string]bool{}},
		log:    log,
		marked: markedPaths{byFolder: map[string][]string{}},
	}
	service := decorate.New(decorate.Deps{Decorations: screen{host: host}, Settings: noSettings{}, Marked: r.marked})
	r.ports = wire.Ports{
		Folders:     hostFolders{host: host},
		Lister:      worktree.New(worktreeRunner{git: git}, nopWarn{}, func() []string { return nil }),
		Threads:     hostThreads{host: host},
		Forge:       r.forge,
		Runner:      execRunner{git: git},
		Statuses:    status.New(git),
		Decorating:  service,
		Decorations: scheduleScreen{host: host},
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

type nopWarn struct{}

func (nopWarn) Warn(string) {}

func (r *rig) deps() schedule.Deps {
	r.ports.Locks = r.locks
	return wire.NewDeps(r.ports)
}

func (r *rig) service() *schedule.Service {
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
	spec := folder.FolderSpec{
		SpaceID: spaceID,
		Key:     key,
		Path:    &path,
		Style:   folder.Style{Label: label},
		State:   folder.FolderState{Phase: folder.PhaseReady},
	}
	if parent != "" {
		spec.Parent = &parent
	}
	if _, err := r.host.Folders.Upsert(spec, nil); err != nil {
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
	r.repo.Git("worktree", "add", "--quiet", path, "-b", name)
	r.repo.Git("-C", path, "commit", "--quiet", "--allow-empty", "-m", name)
	r.repo.Git("-C", path, "push", "--quiet", "-u", "origin", name)
	key = owner.WorktreeKey(r.repo.Dir(), path)
	r.seed(key, parent, path, name)
	return key, path
}

func (r *rig) thread(folderKey string) {
	r.t.Helper()
	r.host.Threads.Seed(thread.ThreadInfo{ID: threadID, SpaceID: spaceID, State: "idle"}, folderKey)
}

func (r *rig) chips() (shown []decoration.Chip) {
	r.t.Helper()
	for _, item := range r.host.Decorations.Get(fakeview.Target{Kind: fakeview.TargetThread, ID: threadID}, reviewChip) {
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

func TestForgePollTimerPutsTheOpenPullOnTheThreadsChips(t *testing.T) {
	r := newRig(t)
	key, _ := r.branch(featBranch, r.repoKey())
	r.thread(key)
	r.forge.pulls[featBranch] = &schedule.PullRequest{Status: "open", Base: mainBranch}
	if err := r.service().Timer(spaceID, schedule.TimerForgePoll); err != nil {
		t.Fatalf("Timer: %v", err)
	}
	requireEqual(t, len(r.chips()), 2)
	requireEqual(t, r.reviewIcon(), "git-pull-request")
}

func TestForgePollTimerAdoptsTheBaseBranchAsParent(t *testing.T) {
	r := newRig(t)
	baseKey, _ := r.branch(featBranch, r.repoKey())
	childKey, _ := r.branch("child", r.repoKey())
	r.forge.pulls["child"] = &schedule.PullRequest{Status: "open", Base: featBranch}
	if err := r.service().Timer(spaceID, schedule.TimerForgePoll); err != nil {
		t.Fatalf("Timer: %v", err)
	}
	moved, _ := r.host.Folders.Find(spaceID, childKey)
	requireEqual(t, *moved.Spec.Parent, baseKey)
}

func TestPRSweepTimerRepollsFoldersWhoseChipShowsAnOpenPull(t *testing.T) {
	r := newRig(t)
	key, _ := r.branch(featBranch, r.repoKey())
	r.thread(key)
	r.forge.pulls[featBranch] = &schedule.PullRequest{Status: "open", Base: mainBranch}
	service := r.service()
	if err := service.Timer(spaceID, schedule.TimerForgePoll); err != nil {
		t.Fatalf("poll: %v", err)
	}
	r.forge.pulls[featBranch] = &schedule.PullRequest{Status: "merged", Base: mainBranch}
	if err := service.Timer(spaceID, schedule.TimerPRSweep); err != nil {
		t.Fatalf("sweep: %v", err)
	}
	requireEqual(t, r.reviewIcon(), "git-merge")
}

func TestOriginSyncTimerFetchesTheBranchOfEachRootWorktree(t *testing.T) {
	r := newRig(t)
	_, path := r.branch(featBranch, r.repoKey())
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
	key, path := r.branch(featBranch, r.repoKey())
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

func branchOf(
	listed []schedule.Folder,
	key string,
) string {
	for _, entry := range listed {
		if entry.Key == key {
			return entry.Branch
		}
	}
	return "<missing>"
}
