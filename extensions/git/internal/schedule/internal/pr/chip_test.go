package pr_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/badge"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/chat"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/port"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/pr"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/row"
)

type chipCase struct {
	name   string
	chip   *pr.Chip
	polled bool
}

func (tc chipCase) run(t *testing.T) {
	w := newWorld(worktree("a", "feat-a"))
	w.threads.inFolder["a"] = []string{"t1"}
	w.decorations.shown["t1"] = []badge.Decoration{{Chip: tc.chip}}
	if err := w.service().Timer(space, schedule.TimerPRSweep); err != nil {
		t.Fatalf("timer = %v", err)
	}
	if got := len(w.forge.asked) == 1; got != tc.polled {
		t.Fatalf("polled = %v, want %v", got, tc.polled)
	}
}

func TestOnlyTheReviewChipWithThePullIconShowsAnOpenPull(t *testing.T) {
	icon, merged, action, other := "git-pull-request", "git-merge", "git.openReview", "git.other"
	cases := []chipCase{
		{name: "review chip with pull icon", chip: &pr.Chip{Icon: &icon, Action: &action}, polled: true},
		{name: "merged icon", chip: &pr.Chip{Icon: &merged, Action: &action}},
		{name: "other action", chip: &pr.Chip{Icon: &icon, Action: &other}},
		{name: "no action", chip: &pr.Chip{Icon: &icon}},
		{name: "no icon", chip: &pr.Chip{Action: &action}},
		{name: "no chip"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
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

func (w *world) service() *schedule.Service {
	return schedule.New(port.Deps{
		Folders:     w.folders,
		Threads:     w.threads,
		Forge:       w.forge,
		Git:         w.vcs,
		Chips:       w.chips,
		Decorations: w.decorations,
		Marked:      w.marked,
		Storage:     w.storage,
		Logger:      w.logger,
	})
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
