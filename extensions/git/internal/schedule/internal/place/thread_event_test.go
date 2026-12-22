package place_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule/badge"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/chat"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/place"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/pull"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/port"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/pr"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/row"
)

type threadEvent func(place.Handler, string, string) error

func threadEvents() map[string]threadEvent {
	return map[string]threadEvent{
		"created": place.Handler.ThreadCreated,
		"moved":   place.Handler.ThreadMoved,
	}
}

func samePlace(
	a placed,
	b placed,
) bool {
	return a.folder == b.folder && slices.Equal(a.threads, b.threads)
}

func TestThreadCreatedAndMovedSetChipsOfTheOwningFolder(t *testing.T) {
	for name, event := range threadEvents() {
		w := newWorld(worktree("a", "feat-a"))
		w.threads.known["t1"] = chat.Thread{ID: "t1", Owned: "a"}
		if err := event(w.service(), space, "t1"); err != nil {
			t.Fatalf("%s = %v", name, err)
		}
		if want := []placed{{folder: "a", threads: []string{"t1"}}}; !slices.EqualFunc(w.chips.placed, want, samePlace) {
			t.Fatalf("%s placed = %v, want %v", name, w.chips.placed, want)
		}
	}
}

func TestThreadCreatedAndMovedClearChipsOutsideGitsFolders(t *testing.T) {
	for name, event := range threadEvents() {
		w := newWorld(worktree("a", "feat-a"))
		w.threads.known["t1"] = chat.Thread{ID: "t1", Owned: "user-folder"}
		if err := event(w.service(), space, "t1"); err != nil {
			t.Fatalf("%s = %v", name, err)
		}
		if !slices.Equal(w.chips.released, []string{"t1"}) || len(w.chips.placed) != 0 {
			t.Fatalf("%s released = %v, placed = %v", name, w.chips.released, w.chips.placed)
		}
	}
}

type eventFailureCase struct {
	name  string
	owned string
	setup func(*world)
}

func (tc eventFailureCase) run(t *testing.T) {
	w := newWorld(worktree("a", "feat-a"))
	w.threads.known["t1"] = chat.Thread{ID: "t1", Owned: tc.owned}
	tc.setup(w)
	if err := w.service().ThreadCreated(space, "t1"); !errors.Is(err, errFault) {
		t.Fatalf("err = %v", err)
	}
}

func TestThreadEventsReportFailures(t *testing.T) {
	cases := []eventFailureCase{
		{name: "thread lookup", owned: "a", setup: func(w *world) { w.threads.err = errFault }},
		{name: "folder listing", owned: "a", setup: func(w *world) { w.folders.listErr = errFault }},
		{name: "chip set", owned: "a", setup: func(w *world) { w.chips.err = errFault }},
		{name: "chip release", owned: "none", setup: func(w *world) { w.chips.err = errFault }},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestThreadOpenedPollsTheBranchOfAWorktreeThread(t *testing.T) {
	w := newWorld(worktree("a", "feat-a"))
	w.threads.known["t1"] = chat.Thread{ID: "t1", Owned: "a"}
	w.forge.pulls["feat-a"] = &pr.PullRequest{Status: "open"}
	if err := w.service().ThreadOpened(space, "t1"); err != nil {
		t.Fatalf("opened = %v", err)
	}
	if want := []pulled{{folder: "a", pull: pr.PullOpen}}; !slices.Equal(w.chips.pulls, want) {
		t.Fatalf("pulls = %v, want %v", w.chips.pulls, want)
	}
}

type skippedOpenCase struct {
	name  string
	owned string
}

func (tc skippedOpenCase) run(t *testing.T) {
	repo := row.Folder{Key: "repo:/repo", Kind: row.KindRepo, Path: "/repo", Branch: "main"}
	w := newWorld(repo, worktree("a", "feat-a"))
	w.threads.known["t1"] = chat.Thread{ID: "t1", Owned: tc.owned}
	if err := w.service().ThreadOpened(space, "t1"); err != nil {
		t.Fatalf("opened = %v", err)
	}
	if len(w.forge.asked) != 0 {
		t.Fatalf("asked = %v", w.forge.asked)
	}
}

func TestThreadOpenedSkipsThreadsOutsideWorktrees(t *testing.T) {
	cases := []skippedOpenCase{
		{name: "user folder", owned: "user-folder"},
		{name: "repo folder", owned: "repo:/repo"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestThreadOpenedReportsAThreadLookupFailure(t *testing.T) {
	w := newWorld(worktree("a", "feat-a"))
	w.threads.err = errFault
	if err := w.service().ThreadOpened(space, "t1"); !errors.Is(err, errFault) {
		t.Fatalf("err = %v", err)
	}
}

type placed struct {
	folder  string
	threads []string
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

const space = "space-1"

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

func (w *world) service() place.Handler {
	return place.New(w.deps(), pull.New(w.deps()))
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

var errFault = errors.New("fault")

type pulled struct {
	folder string
	pull   pr.Pull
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
	bool,
	error,
) {
	f.asked = append(f.asked, cwd+"@"+branch)
	return f.pulls[branch], false, f.err
}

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
	puller pr.Pull,
) error {
	c.pulls = append(c.pulls, pulled{folder: folder, pull: puller})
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
