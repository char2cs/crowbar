package thread_test

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	hostthread "github.com/char2cs/crowbar/extensions/git/internal/host/thread"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
	"github.com/char2cs/crowbar/extensions/git/internal/status"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/schedule"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

func TestThreadViewListReturnsTheIDsInAFolder(t *testing.T) {
	r := newRig(t)
	key, _ := r.branch(featBranch, r.repoKey())
	r.thread(key)
	ids, err := r.deps().Threads.List(key)
	if err != nil || !slices.Equal(ids, []string{threadID}) {
		t.Fatalf("List = %v, %v", ids, err)
	}
	ids, err = r.deps().Threads.List("empty")
	if err != nil || len(ids) != 0 {
		t.Fatalf("List of an empty folder = %v, %v", ids, err)
	}
	r.host.Faults.Inject(fake.CallThreadsList, fake.NewError(fake.KindFailed, "boom"), 1)
	if _, err = r.deps().Threads.List(key); err == nil {
		t.Fatal("List ignored a host failure")
	}
}

type ownedCase struct {
	name   string
	folder string
	want   string
}

func (tc ownedCase) run(r *rig) func(t *testing.T) {
	return func(t *testing.T) {
		r.host.Threads.Seed(fake.ThreadInfo{ID: threadID, SpaceID: spaceID}, tc.folder)
		got, err := r.deps().Threads.Get(threadID)
		if err != nil {
			t.Fatalf("Get: %v", err)
		}
		requireEqual(t, [2]string{got.ID, got.Owned}, [2]string{threadID, tc.want})
	}
}

func TestThreadViewGetNamesTheNearestOwnedFolder(t *testing.T) {
	r := newRig(t)
	key, _ := r.branch(featBranch, r.repoKey())
	r.seed("user:1", key, "/u1", "")
	r.seed("user:2", "user:1", "/u2", "")
	r.seed("user:loop", "user:loop", "/loop", "")
	r.seed("user:orphan", "", "/orphan", "")
	cases := []ownedCase{
		{"owned folder itself", key, key},
		{"user folder under it", "user:1", key},
		{"nested user folder", "user:2", key},
		{"user folders with no owner above", "user:orphan", ""},
		{"parent loop", "user:loop", ""},
		{"no folder", "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run(r))
	}
}

func TestThreadViewGetReportsFailures(t *testing.T) {
	r := newRig(t)
	if _, err := r.deps().Threads.Get("none"); err == nil {
		t.Fatal("Get of a missing thread succeeded")
	}
	r.thread(r.repoKey())
	r.host.Faults.Inject(fake.CallFoldersList, fake.NewError(fake.KindFailed, "boom"), 1)
	if _, err := r.deps().Threads.Get(threadID); err == nil {
		t.Fatal("Get ignored a folder listing failure")
	}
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
	r.seed(folder.RepoKey(repo.Dir()), "", repo.Dir(), "repo")
	return r
}

const featBranch = "feat"

const threadID = "thread-1"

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

func (r *rig) deps() schedule.Deps {
	r.ports.Locks = r.locks
	return wire.NewDeps(r.ports)
}

func (r *rig) service() *schedule.Service {
	return schedule.New(r.deps())
}

func (r *rig) repoKey() string {
	return folder.RepoKey(r.repo.Dir())
}

func (r *rig) seed(
	key string,
	parent string,
	path string,
	label string,
) {
	r.t.Helper()
	spec := fake.FolderSpec{
		SpaceID: spaceID,
		Key:     key,
		Path:    &path,
		Style:   fake.Style{Label: label},
		State:   fake.FolderState{Phase: fake.PhaseReady},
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
	key = folder.WorktreeKey(r.repo.Dir(), path)
	r.seed(key, parent, path, name)
	return key, path
}

func (r *rig) thread(folderKey string) {
	r.t.Helper()
	r.host.Threads.Seed(fake.ThreadInfo{ID: threadID, SpaceID: spaceID, State: "idle"}, folderKey)
}

func (r *rig) chips() (shown []fake.Chip) {
	r.t.Helper()
	for _, item := range r.host.Decorations.Get(fake.Target{Kind: fake.TargetThread, ID: threadID}, reviewChip) {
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

const spaceID = "space-1"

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

type execGit struct {
	exec *fake.Exec
}

func (g execGit) Run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	child, err := g.exec.Run(fake.Command{Template: gitTemplate, Args: args, Cwd: dir})
	if err != nil {
		return cli.Result{}, err
	}
	stdout, stderr := child.Output()
	exit, err := child.Wait()
	return cli.Result{Stdout: string(stdout), Stderr: string(stderr), ExitCode: int(exit)}, err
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

type screen struct {
	host *fake.Host
}

func (s screen) Set(
	target decorate.Target,
	surface string,
	items []decorate.Decoration,
) error {
	var shown []fake.Decoration
	for _, item := range items {
		if item.Chip != nil {
			shown = append(shown, fake.Decoration{Chip: chipOf(*item.Chip)})
		}
	}
	return s.host.Decorations.Set(fakeTargetOf(target.Kind, target.ID, target.Path), surface, shown)
}

func (s screen) Clear(
	target decorate.Target,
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
		return fake.NewError(fake.KindNotFound, key)
	}
	found.Spec.Parent = &parent
	_, err := h.host.Folders.Upsert(found.Spec, &found.Rev)
	return err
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

type nopWarn struct{}

func (nopWarn) Warn(string) {}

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

type execRunner struct {
	git execGit
}

func (r execRunner) Run(req cli.Request) (
	result cli.Result,
	err error,
) {
	return r.git.Run(req.Cwd, req.Args...)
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

const mainBranch = "main"

const reviewChip = "thread-header.chips"

const gitTemplate = "git"

func chipOf(chip decorate.Chip) (shown *fake.Chip) {
	shown = &fake.Chip{Icon: chip.Icon, Tooltip: chip.Tooltip, Action: chip.Action}
	for _, segment := range chip.Segments {
		shown.Segments = append(shown.Segments, fake.Segment{Text: segment.Text, Tone: string(segment.Tone), Mono: segment.Mono})
	}
	return shown
}

func fakeTargetOf[K ~string](
	kind K,
	id string,
	path string,
) fake.Target {
	return fake.Target{Kind: fake.TargetKind(kind), ID: id, Path: path}
}

func hostFolderOf(entry fake.Folder) hostfolder.Folder {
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
