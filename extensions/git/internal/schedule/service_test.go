package schedule_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
)

const space = "space-1"

var errFault = errors.New("fault")

type reparent struct {
	key    string
	parent string
}

type folders struct {
	listed     []schedule.Folder
	listErr    error
	reparented []reparent
	moveErr    error
}

func (f *folders) List(string) (
	[]schedule.Folder,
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
	known    map[string]schedule.Thread
	err      error
}

func (t *threads) List(folder string) (
	[]string,
	error,
) {
	return t.inFolder[folder], t.err
}

func (t *threads) Get(id string) (
	schedule.Thread,
	error,
) {
	return t.known[id], t.err
}

type forge struct {
	pulls map[string]*schedule.PullRequest
	asked []string
	err   error
}

func (f *forge) PollOnView(
	cwd string,
	branch string,
) (
	*schedule.PullRequest,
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

type pulled struct {
	folder string
	pull   schedule.Pull
}

type placed struct {
	folder  string
	threads []string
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
	pull schedule.Pull,
) error {
	c.pulls = append(c.pulls, pulled{folder: folder, pull: pull})
	return c.err
}

func (c *chips) Release(thread string) error {
	c.released = append(c.released, thread)
	return c.err
}

type decorations struct {
	shown   map[string][]schedule.Decoration
	cleared []schedule.Target
	err     error
}

func (d *decorations) Get(
	target schedule.Target,
	_ string,
) []schedule.Decoration {
	return d.shown[target.ID]
}

func (d *decorations) Clear(
	target schedule.Target,
	surface string,
) error {
	d.cleared = append(d.cleared, schedule.Target{Kind: target.Kind, ID: target.ID, Path: target.Path + "#" + surface})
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

func newWorld(listed ...schedule.Folder) *world {
	return &world{
		folders:     &folders{listed: listed},
		threads:     &threads{inFolder: map[string][]string{}, known: map[string]schedule.Thread{}},
		forge:       &forge{pulls: map[string]*schedule.PullRequest{}},
		vcs:         &vcs{},
		chips:       &chips{},
		decorations: &decorations{shown: map[string][]schedule.Decoration{}},
		marked:      &marked{recorded: map[string][]string{}},
		storage:     &storage{},
		logger:      &logger{},
	}
}

func (w *world) service() *schedule.Service {
	return schedule.New(schedule.Deps{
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

func worktree(
	key string,
	branch string,
) schedule.Folder {
	return schedule.Folder{
		ID:     "id-" + key,
		Key:    key,
		Kind:   schedule.KindWorktree,
		Root:   "/repo",
		Path:   "/wt/" + key,
		Branch: branch,
	}
}

func under(
	folder schedule.Folder,
	parent string,
) schedule.Folder {
	folder.Parent = parent
	return folder
}

func chipShowing(icon string) []schedule.Decoration {
	action := "git.openReview"
	return []schedule.Decoration{{Chip: &schedule.Chip{Icon: &icon, Action: &action}}}
}

func openPullChip() []schedule.Decoration {
	return chipShowing("git-pull-request")
}

func mergedPullChip() []schedule.Decoration {
	return chipShowing("git-merge")
}

func TestNewServesTimersOverTheGivenDeps(t *testing.T) {
	w := newWorld(worktree("a", "feat-a"))
	if err := w.service().Timer(space, schedule.TimerForgePoll); err != nil {
		t.Fatalf("timer = %v", err)
	}
	if len(w.forge.asked) != 1 {
		t.Fatalf("polled = %v", w.forge.asked)
	}
}
