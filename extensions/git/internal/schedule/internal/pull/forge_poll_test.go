package pull_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/badge"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/chat"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/port"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/pr"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/row"
)

func TestForgePollRePollsEveryWorktreeAndPushesItsPull(t *testing.T) {
	w := newWorld(
		row.Folder{Key: "repo:/repo", Kind: row.KindRepo, Path: "/repo", Branch: "main"},
		worktree("a", "feat-a"),
		worktree("b", "feat-b"),
		row.Folder{Key: "ph", Kind: row.KindWorktree, Branch: "later"},
	)
	w.forge.pulls["feat-a"] = &pr.PullRequest{Status: "merged"}
	w.forge.pulls["feat-b"] = &pr.PullRequest{Status: "bogus"}
	if err := w.service().Timer(space, schedule.TimerForgePoll); err != nil {
		t.Fatalf("timer = %v", err)
	}
	wantAsked := []string{"/wt/a@feat-a", "/wt/b@feat-b"}
	if !slices.Equal(w.forge.asked, wantAsked) {
		t.Fatalf("asked = %v, want %v", w.forge.asked, wantAsked)
	}
	wantPulls := []pulled{{folder: "a", pull: pr.PullMerged}, {folder: "b", pull: pr.PullNone}}
	if !slices.Equal(w.chips.pulls, wantPulls) {
		t.Fatalf("pulls = %v, want %v", w.chips.pulls, wantPulls)
	}
}

type pollFailureCase struct {
	name   string
	setup  func(*world)
	polled int
}

func (tc pollFailureCase) run(t *testing.T) {
	w := newWorld(worktree("a", "feat-a"), worktree("b", "feat-b"))
	tc.setup(w)
	err := w.service().Timer(space, schedule.TimerForgePoll)
	if !errors.Is(err, errFault) {
		t.Fatalf("err = %v", err)
	}
	if len(w.forge.asked) != tc.polled {
		t.Fatalf("asked = %v", w.forge.asked)
	}
}

func TestForgePollKeepsGoingPastOneFailure(t *testing.T) {
	cases := []pollFailureCase{
		{name: "listing", setup: func(w *world) { w.folders.listErr = errFault }},
		{name: "forge", setup: func(w *world) { w.forge.err = errFault }, polled: 2},
		{name: "chips", setup: func(w *world) { w.chips.err = errFault }, polled: 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type pulled struct {
	folder string
	pull   pr.Pull
}

type world struct {
	protector   *protector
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

func (w *world) service() schedule.Service {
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
		Protector:   w.protector,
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
	protected map[string]bool
	pulls     map[string]*pr.PullRequest
	asked     []string
	err       error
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
	return f.pulls[branch], f.protected[branch], f.err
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

type placed struct {
	folder  string
	threads []string
}

type protector struct {
	unlocked  bool
	failure   error
	protected []string
}

func (l *protector) Protect(
	_ string,
	folder row.Folder,
) (
	bool,
	error,
) {
	l.protected = append(l.protected, folder.Key)
	return !l.unlocked, l.failure
}
