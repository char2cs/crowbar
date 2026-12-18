package cleanup_test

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
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/row"
)

func TestFolderDeletedCleansOnlyGitsOwnStorageAndDecorations(t *testing.T) {
	w := newWorld()
	w.storage.keys = []string{"locks/wt-a", "locks/wt-b", "review/wt-a/t1", "review/wt-a/viewed", "review/wt-b/t2", "review/wt-ab/t3"}
	w.marked.paths = []string{"/wt/a/x.go"}
	if err := w.service().FolderDeleted(space, "id-a", "wt-a"); err != nil {
		t.Fatalf("deleted = %v", err)
	}
	wantDeleted := []string{"review/wt-a/t1", "review/wt-a/viewed", "locks/wt-a"}
	if !slices.Equal(w.storage.deleted, wantDeleted) {
		t.Fatalf("deleted = %v, want %v", w.storage.deleted, wantDeleted)
	}
	wantCleared := []row.Target{
		{Kind: row.TargetFolder, ID: "id-a", Path: "#row.subtitle"},
		{Kind: row.TargetFolder, ID: "id-a", Path: "#row.badges"},
		{Kind: row.TargetFile, ID: space, Path: "/wt/a/x.go#row.badges"},
	}
	if !slices.Equal(w.decorations.cleared, wantCleared) {
		t.Fatalf("cleared = %v, want %v", w.decorations.cleared, wantCleared)
	}
	if recorded, found := w.marked.recorded["id-a"]; !found || len(recorded) != 0 {
		t.Fatalf("recorded = %v", w.marked.recorded)
	}
}

func TestFolderDeletedLeavesTheMarksAloneWhenNothingWasBadged(t *testing.T) {
	w := newWorld()
	if err := w.service().FolderDeleted(space, "id-a", "wt-a"); err != nil {
		t.Fatalf("deleted = %v", err)
	}
	if len(w.marked.recorded) != 0 {
		t.Fatalf("recorded = %v", w.marked.recorded)
	}
}

type deletedFailureCase struct {
	name  string
	setup func(*world)
}

func (tc deletedFailureCase) run(t *testing.T) {
	w := newWorld()
	w.marked.paths = []string{"/wt/a/x.go"}
	tc.setup(w)
	if err := w.service().FolderDeleted(space, "id-a", "wt-a"); !errors.Is(err, errFault) {
		t.Fatalf("err = %v", err)
	}
}

func TestFolderDeletedReportsFailures(t *testing.T) {
	cases := []deletedFailureCase{
		{name: "storage", setup: func(w *world) { w.storage.err = errFault }},
		{name: "decorations", setup: func(w *world) { w.decorations.err = errFault }},
		{name: "marked", setup: func(w *world) { w.marked.err = errFault }},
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

var errFault = errors.New("fault")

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
