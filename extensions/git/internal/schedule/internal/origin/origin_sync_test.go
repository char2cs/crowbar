package origin_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/badge"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/chat"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/port"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/pr"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/remote"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/row"
)

func lockedRoot(
	key string,
	branch string,
) row.Folder {
	root := worktree(key, branch)
	root.Locked = true
	return root
}

func TestOriginSyncFetchesEveryRootWorktreeOnly(t *testing.T) {
	w := newWorld(
		lockedRoot("main", "main"),
		under(worktree("kid", "feat"), "main"),
		under(worktree("top", "feat-top"), "repo:/repo"),
	)
	if err := w.service().Timer(space, schedule.TimerOriginSync); err != nil {
		t.Fatalf("timer = %v", err)
	}
	if want := []string{"/wt/main@main", "/wt/top@feat-top"}; !slices.Equal(w.vcs.fetched, want) {
		t.Fatalf("fetched = %v, want %v", w.vcs.fetched, want)
	}
	if len(w.vcs.forwarded) != 0 {
		t.Fatalf("forwarded on a timer: %v", w.vcs.forwarded)
	}
}

func TestSpaceOpenedFastForwardsOnlyLockedIdleRoots(t *testing.T) {
	busy := lockedRoot("busy", "busy")
	busy.Busy = true
	w := newWorld(lockedRoot("main", "main"), worktree("free", "free"), busy)
	if err := w.service().SpaceOpened(space); err != nil {
		t.Fatalf("opened = %v", err)
	}
	if want := []string{"/wt/main@origin/main"}; !slices.Equal(w.vcs.forwarded, want) {
		t.Fatalf("forwarded = %v, want %v", w.vcs.forwarded, want)
	}
	if len(w.vcs.fetched) != 3 {
		t.Fatalf("fetched = %v", w.vcs.fetched)
	}
}

type loggedCase struct {
	name  string
	setup func(*vcs)
	debug int
	warn  int
}

func (tc loggedCase) run(t *testing.T) {
	w := newWorld(lockedRoot("main", "main"))
	tc.setup(w.vcs)
	if err := w.service().SpaceOpened(space); err != nil {
		t.Fatalf("opened = %v", err)
	}
	if len(w.logger.debug) != tc.debug || len(w.logger.warn) != tc.warn {
		t.Fatalf("debug=%v warn=%v", w.logger.debug, w.logger.warn)
	}
}

func TestOriginSyncLogsInsteadOfFailing(t *testing.T) {
	cases := []loggedCase{
		{name: "fetch fails", setup: func(v *vcs) { v.fetchErr = errFault }, debug: 1},
		{name: "dirty tree", setup: func(v *vcs) { v.forwardErr = remote.DirtyTreeError{Cwd: "/wt/main"} }, debug: 1},
		{name: "other failure", setup: func(v *vcs) { v.forwardErr = errFault }, warn: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestSpaceOpenedReportsAListingFailure(t *testing.T) {
	w := newWorld()
	w.folders.listErr = errFault
	if err := w.service().SpaceOpened(space); !errors.Is(err, errFault) {
		t.Fatalf("err = %v", err)
	}
}

func worktree(
	key string,
	branch string,
) row.Folder {
	return row.Folder{
		ID:     "id-" + key,
		Key:    key,
		Kind:   row.KindWorktree,
		Root:   "/repo",
		Path:   "/wt/" + key,
		Branch: branch,
	}
}

func newWorld(listed ...row.Folder) *world {
	return &world{
		folders:     &folders{listed: listed},
		threads:     &threads{inFolder: map[string][]string{}, known: map[string]chat.Thread{}},
		forge:       &forge{pulls: map[string]*pr.PullRequest{}},
		vcs:         &vcs{},
		chips:       &chips{},
		decorations: &decorations{shown: map[string][]badge.Decoration{}},
		marked:      &marked{recorded: map[string][]string{}},
		storage:     &storage{},
		logger:      &logger{},
	}
}

func under(
	folder row.Folder,
	parent string,
) row.Folder {
	folder.Parent = parent
	return folder
}

const space = "space-1"

type vcs struct {
	fetched    []string
	forwarded  []string
	fetchErr   error
	forwardErr error
}

func (v *vcs) Fetch(
	cwd string,
	branch string,
) error {
	v.fetched = append(v.fetched, cwd+"@"+branch)
	return v.fetchErr
}

func (v *vcs) FastForward(
	cwd string,
	ref string,
) error {
	v.forwarded = append(v.forwarded, cwd+"@"+ref)
	return v.forwardErr
}

var errFault = errors.New("fault")

type world struct {
	folders     *folders
	threads     *threads
	forge       *forge
	vcs         *vcs
	chips       *chips
	decorations *decorations
	marked      *marked
	storage     *storage
	logger      *logger
}

func (w *world) service() *schedule.Service {
	return schedule.New(w.deps())
}

func (w *world) deps() port.Deps {
	return port.Deps{
		Folders:     w.folders,
		Threads:     w.threads,
		Forge:       w.forge,
		Git:         w.vcs,
		Chips:       w.chips,
		Decorations: w.decorations,
		Marked:      w.marked,
		Storage:     w.storage,
		Logger:      w.logger,
	}
}

type folders struct {
	listed     []row.Folder
	listErr    error
	reparented []reparent
	moveErr    error
}

func (f *folders) List(string) (
	[]row.Folder,
	error,
) {
	return slices.Clone(f.listed), f.listErr
}

func (f *folders) Reparent(
	_ string,
	key string,
	parent string,
) error {
	f.reparented = append(f.reparented, reparent{key: key, parent: parent})
	return f.moveErr
}

type threads struct {
	inFolder map[string][]string
	known    map[string]chat.Thread
	err      error
}

func (t *threads) List(folder string) (
	[]string,
	error,
) {
	return t.inFolder[folder], t.err
}

func (t *threads) Get(id string) (
	chat.Thread,
	error,
) {
	return t.known[id], t.err
}

type forge struct {
	pulls map[string]*pr.PullRequest
	asked []string
	err   error
}

func (f *forge) PollOnView(
	cwd string,
	branch string,
) (
	*pr.PullRequest,
	error,
) {
	f.asked = append(f.asked, cwd+"@"+branch)
	return f.pulls[branch], f.err
}

type chips struct {
	placed   []placed
	pulls    []pulled
	released []string
	err      error
}

func (c *chips) Set(
	_ string,
	folder string,
	threads []string,
) error {
	c.placed = append(c.placed, placed{folder: folder, threads: threads})
	return c.err
}

func (c *chips) Pull(
	_ string,
	folder string,
	pull pr.Pull,
) error {
	c.pulls = append(c.pulls, pulled{folder: folder, pull: pull})
	return c.err
}

func (c *chips) Release(thread string) error {
	c.released = append(c.released, thread)
	return c.err
}

type decorations struct {
	shown   map[string][]badge.Decoration
	cleared []row.Target
	err     error
}

func (d *decorations) Get(
	target row.Target,
	_ string,
) []badge.Decoration {
	return d.shown[target.ID]
}

func (d *decorations) Clear(
	target row.Target,
	surface string,
) error {
	d.cleared = append(d.cleared, row.Target{Kind: target.Kind, ID: target.ID, Path: target.Path + "#" + surface})
	return d.err
}

type marked struct {
	paths    []string
	recorded map[string][]string
	err      error
}

func (m *marked) Badged(string) (
	[]string,
	error,
) {
	return m.paths, m.err
}

func (m *marked) Record(
	folder string,
	paths []string,
) error {
	m.recorded[folder] = paths
	return m.err
}

type storage struct {
	keys    []string
	deleted []string
	err     error
}

func (s *storage) List(prefix string) (
	found []string,
	err error,
) {
	for _, key := range s.keys {
		if strings.HasPrefix(key, prefix) {
			found = append(found, key)
		}
	}
	return found, s.err
}

func (s *storage) Delete(key string) error {
	s.deleted = append(s.deleted, key)
	return s.err
}

type logger struct {
	debug []string
	warn  []string
}

func (l *logger) Debug(message string) {
	l.debug = append(l.debug, message)
}

func (l *logger) Warn(message string) {
	l.warn = append(l.warn, message)
}

type reparent struct {
	key    string
	parent string
}

type placed struct {
	folder  string
	threads []string
}

type pulled struct {
	folder string
	pull   pr.Pull
}
