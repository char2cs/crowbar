package folder_test

import (
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/drift"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/failure"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	folderrepo "github.com/char2cs/crowbar/extensions/git/internal/folder/repo"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

type removalCase struct {
	name     string
	phase    record.Phase
	detached bool
	present  bool
	removed  bool
}

func TestReconcileRemovalsOnlyForReadyOrDetachedWithPathGone(t *testing.T) {
	tests := []removalCase{
		{"ready and gone", record.PhaseReady, false, false, true},
		{"detached and gone", record.PhaseFailed, true, false, true},
		{"ready and present", record.PhaseReady, false, true, false},
		{"busy and gone", record.PhaseBusy, false, false, false},
		{"failed and gone", record.PhaseFailed, false, false, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			runRemoval(t, test)
		})
	}
}

func runRemoval(
	t *testing.T,
	test removalCase,
) {
	t.Helper()
	w := newWorld()
	w.addRepo()
	key := owner.WorktreeKey(repoRoot, wtPath)
	stored := w.addWorktree(wtPath, "feat")
	stored.Spec.State = record.State{Phase: test.phase}
	stored.Detached = test.detached
	w.folders[key] = stored
	w.present[wtPath] = test.present
	w.worktrees = []folderrepo.Worktree{{Path: wtPath, Branch: "feat", Prunable: !test.present}}
	requireNoError(t, w.opened())
	if got := len(w.removed) == 1; got != test.removed {
		t.Fatalf("removed = %v, want %v", w.removed, test.removed)
	}
}

type statCase struct {
	name    string
	listed  []folderrepo.Worktree
	stats   int
	removed bool
}

func (tc statCase) run(t *testing.T) {
	w := newWorld()
	w.addRepo()
	w.addWorktree(wtPath, "feat")
	w.present[wtPath] = !tc.removed
	w.worktrees = tc.listed
	requireNoError(t, w.opened())
	if w.stats[wtPath] != tc.stats {
		t.Fatalf("stats = %d, want %d", w.stats[wtPath], tc.stats)
	}
	if got := len(w.removed) == 1; got != tc.removed {
		t.Fatalf("removed = %v, want %v", w.removed, tc.removed)
	}
}

func TestReconcileLooksOnlyAtWorktreesGitCannotVouchFor(t *testing.T) {
	tests := []statCase{
		{name: "listed", listed: []folderrepo.Worktree{{Path: wtPath, Branch: "feat"}}},
		{name: "prunable", listed: []folderrepo.Worktree{{Path: wtPath, Prunable: true}}, stats: 1, removed: true},
		{name: "locked and deleted", listed: []folderrepo.Worktree{{Path: wtPath, Locked: true}}, stats: 1, removed: true},
		{name: "locked and present", listed: []folderrepo.Worktree{{Path: wtPath, Locked: true}}, stats: 1},
		{name: "unlisted and deleted", stats: 1, removed: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func requireNoError(
	t *testing.T,
	err error,
) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestReconcileNeverAdoptsUnownedWorktrees(t *testing.T) {
	w := newWorld()
	w.addRepo()
	w.worktrees = []folderrepo.Worktree{{Path: "/elsewhere/user-made", Branch: "hack"}}
	requireNoError(t, w.opened())
	if len(w.folders) != 1 {
		t.Fatalf("folders = %v", w.folders)
	}
}

func TestReconcileMissingGrantRemovesNothing(t *testing.T) {
	tests := []struct {
		name string
		set  func(w *world)
	}{
		{"process denied", func(w *world) {
			w.verifyErr, w.listErr = failure.DeniedError{Op: "process"}, failure.DeniedError{Op: "process"}
		}},
		{"fs denied", func(w *world) { w.statErr = failure.DeniedError{Op: "fs"} }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			runDenied(t, test.set)
		})
	}
}

func runDenied(
	t *testing.T,
	deny func(w *world),
) {
	t.Helper()
	w := newWorld()
	w.addRepo()
	w.addWorktree(wtPath, "feat")
	w.present[wtPath] = false
	deny(w)
	requireNoError(t, w.opened())
	if len(w.removed) != 0 {
		t.Fatalf("removed %v", w.removed)
	}
}

func TestReconcileNotARepositoryFailsRepoOnly(t *testing.T) {
	w := newWorld()
	repo := w.addRepo()
	w.verifyErr = failure.NotRepositoryError{Dir: repoRoot}
	w.addWorktree(wtPath, "feat")
	w.present[wtPath] = false
	requireNoError(t, w.opened())
	got := w.folders[repo.Spec.Key].Spec.State
	if got.Phase != record.PhaseFailed {
		t.Fatalf("state = %+v", got)
	}
	if got.Detail == "" {
		t.Fatal("failed without a reason")
	}
	if len(w.removed) != 0 {
		t.Fatalf("removed %v", w.removed)
	}
}

func TestReconcileRecoveredRepoReturnsToReady(t *testing.T) {
	w := newWorld()
	repo := w.addRepo()
	repo.Spec.State = record.State{Phase: record.PhaseFailed, Detail: "not a git repository"}
	w.folders[repo.Spec.Key] = repo
	requireNoError(t, w.opened())
	if got := w.folders[repo.Spec.Key].Spec.State.Phase; got != record.PhaseReady {
		t.Fatalf("phase = %v", got)
	}
}

func TestReconcileReportsOtherVerifyFailures(t *testing.T) {
	w := newWorld()
	w.addRepo()
	w.verifyErr = errors.New("boom")
	if err := w.opened(); err == nil {
		t.Fatal("want error")
	}
}

func TestReconcileLabelsFollowBranchAndLock(t *testing.T) {
	tests := []labelCase{
		{"unlocked", false, record.FontText, record.TitleFromThread},
		{"locked", true, record.FontMono, record.TitleFromLabel},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			runLabel(t, test)
		})
	}
}

type labelCase struct {
	name      string
	locked    bool
	font      record.Font
	titleFrom record.TitleFrom
}

func runLabel(
	t *testing.T,
	test labelCase,
) {
	t.Helper()
	w := newWorld()
	w.addRepo()
	key := owner.WorktreeKey(repoRoot, wtPath)
	w.addWorktree(wtPath, "old")
	w.locked[key] = test.locked
	w.worktrees = []folderrepo.Worktree{{Path: wtPath, Branch: "feat/new"}}
	requireNoError(t, w.opened())
	want := record.Style{Label: "feat/new", Font: test.font, TitleFrom: test.titleFrom}
	if got := w.folders[key].Spec.Style; got != want {
		t.Fatalf("style = %+v, want %+v", got, want)
	}
}

func TestReconcilePlaceholderLabelsFromKey(t *testing.T) {
	w := newWorld()
	w.addRepo()
	key := owner.BranchKey(repoRoot, "main")
	w.add(key, record.Spec{State: record.State{Phase: record.PhaseReady}})
	requireNoError(t, w.opened())
	requireText(t, w.folders[key].Spec.Style.Label, "main")
}

func TestReconcileTreatsABranchRowWithAPathAsAWorktree(t *testing.T) {
	w := newWorld()
	w.addRepo()
	key := owner.BranchKey(repoRoot, "old")
	path := wtPath
	w.present[path] = true
	w.add(key, record.Spec{Path: &path, State: record.State{Phase: record.PhaseReady}})
	w.worktrees = []folderrepo.Worktree{{Path: wtPath, Branch: "feat/new"}}
	requireNoError(t, w.opened())
	requireText(t, w.folders[key].Spec.Style.Label, "feat/new")
	w.present[wtPath] = false
	w.worktrees = nil
	requireNoError(t, w.opened())
	if !slices.Equal(w.removed, []string{key}) {
		t.Fatalf("removed = %v", w.removed)
	}
}

func TestReconcileLeavesBusyFolderStyleAlone(t *testing.T) {
	w := newWorld()
	w.addRepo()
	key := owner.WorktreeKey(repoRoot, wtPath)
	stored := w.addWorktree(wtPath, "old")
	stored.Spec.State = record.State{Phase: record.PhaseBusy, Detail: "Creating worktree"}
	w.folders[key] = stored
	w.worktrees = []folderrepo.Worktree{{Path: wtPath, Branch: "new"}}
	requireNoError(t, w.opened())
	requireText(t, w.folders[key].Spec.Style.Label, "old")
}

func TestReconcileIgnoresUserFolders(t *testing.T) {
	w := newWorld()
	w.add("user-folder", record.Spec{})
	requireNoError(t, w.opened())
	if len(w.upserts) != 0 || len(w.removed) != 0 {
		t.Fatalf("touched user folder: %v %v", w.upserts, w.removed)
	}
}

func TestARepoEventTouchesOnlyThatRepository(t *testing.T) {
	w := newWorld()
	w.addRepo()
	otherRoot := "/work/other"
	otherWorktree := "/work/other-wt"
	w.present[otherRoot] = true
	w.add(owner.RepoKey(otherRoot), record.Spec{
		Path:  &otherRoot,
		State: record.State{Phase: record.PhaseReady},
	})
	w.add(owner.WorktreeKey(otherRoot, otherWorktree), record.Spec{
		Path:  &otherWorktree,
		State: record.State{Phase: record.PhaseReady},
	})
	w.present[otherWorktree] = false
	requireNoError(t, w.signalled(owner.RepoKey(repoRoot)))
	if len(w.removed) != 0 {
		t.Fatalf("removed = %v", w.removed)
	}
	requireNoError(t, w.signalled(owner.RepoKey(otherRoot)))
	if len(w.removed) != 1 {
		t.Fatalf("removed = %v", w.removed)
	}
}

func TestARepoEventReachesOnlyTheRowsThatMoved(t *testing.T) {
	w := newWorld()
	repo := w.addRepo()
	other := "/home/u/.crowbar/spaces/space-1/git/other.1"
	first := w.addWorktree(wtPath, "feat")
	w.addWorktree(other, "side")
	w.worktrees = []folderrepo.Worktree{
		{Path: wtPath, Branch: "feat"},
		{Path: other, Branch: "side"},
	}
	requireNoError(t, w.opened())
	w.refreshed = nil
	w.worktrees[0].Branch = "feat-renamed"
	requireNoError(t, w.signalled(repo.Spec.Key))
	if want := []string{repo.Spec.Key, first.Spec.Key}; !slices.Equal(w.refreshed, want) {
		t.Fatalf("refreshed = %v, want %v", w.refreshed, want)
	}
	if label := w.folders[first.Spec.Key].Spec.Style.Label; label != "feat-renamed" {
		t.Fatalf("label = %q", label)
	}
}

func TestEveryCallDoesTheWorkOfOneRowHoweverManyWorktreesThereAre(t *testing.T) {
	for _, worktrees := range []int{1, 40} {
		w := newWorld()
		w.addRepo()
		for index := range worktrees {
			path := fmt.Sprintf("/trees/%d", index)
			w.addWorktree(path, "feat")
			w.worktrees = append(w.worktrees, folderrepo.Worktree{Path: path, Branch: "feat"})
		}
		requireNoError(t, w.opened())
		if w.busiest != 1 || len(w.refreshed) != worktrees+1 {
			t.Fatalf("%d worktrees: refreshed %d rows, %d in one call", worktrees, len(w.refreshed), w.busiest)
		}
	}
}

func TestARepoThatBreaksOrRecoversIsShownOnEveryRow(t *testing.T) {
	w := newWorld()
	repo := w.addRepo()
	row := w.addWorktree(wtPath, "feat")
	w.worktrees = []folderrepo.Worktree{{Path: wtPath, Branch: "feat"}}
	requireNoError(t, w.opened())
	for _, broken := range []error{failure.NotRepositoryError{Dir: repoRoot}, nil} {
		w.verifyErr, w.offered = broken, nil
		requireNoError(t, w.signalled(repo.Spec.Key))
		if want := []string{repo.Spec.Key, row.Spec.Key}; !slices.Equal(w.offeredKeys(), want) {
			t.Fatalf("broken by %v: offered = %v, want %v", broken, w.offeredKeys(), want)
		}
	}
}

func TestRevisitHandsOverARepositoryWithItsRows(t *testing.T) {
	w := newWorld()
	repo := w.addRepo()
	row := w.addWorktree(wtPath, "feat")
	requireNoError(t, w.service().Revisit(space, repo.Spec.Key))
	if want := []string{repo.Spec.Key, row.Spec.Key}; !slices.Equal(w.waiting, want) || len(w.refreshed) != 0 {
		t.Fatalf("waiting = %v, refreshed = %v", w.waiting, w.refreshed)
	}
}

func TestRefreshWorktreeTouchesOnlyItself(t *testing.T) {
	w := newWorld()
	w.addRepo()
	first := w.addWorktree(wtPath, "feat")
	w.addWorktree("/other", "side")
	w.worktrees = []folderrepo.Worktree{{Path: wtPath, Branch: "feat"}}
	requireNoError(t, w.service().Refresh(space, first.Spec.Key))
	if !slices.Equal(w.refreshed, []string{first.Spec.Key}) {
		t.Fatalf("refreshed = %v", w.refreshed)
	}
}

func TestRefreshIgnoresForeignFolders(t *testing.T) {
	w := newWorld()
	w.add("user-folder", record.Spec{})
	requireNoError(t, w.service().Refresh(space, "user-folder"))
	if len(w.refreshed) != 0 {
		t.Fatalf("refreshed = %v", w.refreshed)
	}
}

func (w *world) rename(
	key string,
	path string,
	branch string,
) {
	renamed := w.folders[key]
	renamed.Spec.Style.Label = branch
	renamed.Rev++
	w.folders[key] = renamed
	for index, listed := range w.worktrees {
		if listed.Path == path {
			w.worktrees = slices.Clone(w.worktrees)
			w.worktrees[index].Branch = branch
		}
	}
}

func requireRenameKept(
	t *testing.T,
	sourceKey string,
) {
	t.Helper()
	const otherPath = "/trees/other"
	w := newWorld()
	w.addRepo()
	first := w.addWorktree(wtPath, "feature/tools")
	second := w.addWorktree(otherPath, "side")
	w.worktrees = []folderrepo.Worktree{{Path: wtPath, Branch: "feature/tools"}, {Path: otherPath, Branch: "side"}}
	w.syncs = func(synced string) {
		if synced == first.Spec.Key {
			w.rename(first.Spec.Key, wtPath, "flows/renamed")
		}
	}
	requireNoError(t, w.signalled(sourceKey))
	if label := w.folders[first.Spec.Key].Spec.Style.Label; label != "flows/renamed" {
		t.Fatalf("from %s: label = %q", sourceKey, label)
	}
	if label := w.folders[second.Spec.Key].Spec.Style.Label; label != "side" {
		t.Fatalf("from %s: untouched label = %q", sourceKey, label)
	}
}

func TestRefreshKeepsARenameThatLandsWhileItIsStillReading(t *testing.T) {
	sources := map[string]string{"the renamed worktree": owner.WorktreeKey(repoRoot, wtPath), "its repository": owner.RepoKey(repoRoot)}
	for name, source := range sources {
		t.Run(name, func(t *testing.T) {
			requireRenameKept(t, source)
		})
	}
}

func TestRefreshReupsertsLabelAfterBranchSwitch(t *testing.T) {
	w := newWorld()
	w.addRepo()
	stored := w.addWorktree(wtPath, "before")
	w.worktrees = []folderrepo.Worktree{{Path: wtPath, Branch: "after"}}
	requireNoError(t, w.service().Refresh(space, stored.Spec.Key))
	if label := w.folders[stored.Spec.Key].Spec.Style.Label; label != "after" {
		t.Fatalf("label = %q", label)
	}
	before := len(w.upserts)
	requireNoError(t, w.service().Refresh(space, stored.Spec.Key))
	if len(w.upserts) != before {
		t.Fatal("unchanged label was upserted again")
	}
}

var errStaleRev = errors.New("conflict")

func (w *world) rewrite(
	key string,
	change func(spec *record.Spec),
) {
	stored := w.folders[key]
	change(&stored.Spec)
	stored.Rev++
	w.folders[key] = stored
}

func appended(current *string) *string {
	next := "v"
	if current != nil {
		next = *current + next
	}
	return &next
}

type rivalCase struct {
	name    string
	rivals  int
	change  func(spec *record.Spec)
	locked  bool
	want    record.Style
	upserts int
	fails   bool
}

func (tc rivalCase) run(t *testing.T) {
	w := newWorld()
	w.addRepo()
	key := w.addWorktree(wtPath, "old").Spec.Key
	w.worktrees = []folderrepo.Worktree{{Path: wtPath, Branch: "feat"}}
	for range tc.rivals {
		w.rivals = append(w.rivals, func(w *world) {
			w.locked[key] = tc.locked
			w.rewrite(key, tc.change)
		})
	}
	err := w.service().Refresh(space, key)
	var conflict failure.ConflictError
	if errors.As(err, &conflict) != tc.fails {
		t.Fatalf("err = %v, fails %v", err, tc.fails)
	}
	if got := w.folders[key].Spec.Style; !reflect.DeepEqual(got, tc.want) {
		t.Fatalf("style = %+v, want %+v", got, tc.want)
	}
	if len(w.upserts) != tc.upserts {
		t.Fatalf("upserts = %d, want %d", len(w.upserts), tc.upserts)
	}
}

func TestAConflictingWriteIsReadAgainAndApplied(t *testing.T) {
	mark, eight := "+", "vvvvvvvv"
	plus := &mark
	subtext := func(spec *record.Spec) { spec.Style.Subtext = plus }
	busy := func(spec *record.Spec) { spec.State = record.State{Phase: record.PhaseBusy} }
	untouched := record.Style{Label: "old", Font: record.FontText, TitleFrom: record.TitleFromThread}
	rival := record.Style{Label: "feat", Font: record.FontText, TitleFrom: record.TitleFromThread, Subtext: plus}
	lockedRival := record.Style{Label: "feat", Font: record.FontMono, TitleFrom: record.TitleFromLabel, Subtext: plus}
	cases := []rivalCase{
		{name: "keeps what the other writer wrote", rivals: 1, change: subtext, want: rival, upserts: 1},
		{name: "reads the lock again", rivals: 1, change: subtext, locked: true, want: lockedRival, upserts: 1},
		{name: "leaves a row that turned busy", rivals: 1, change: busy, want: untouched},
		{name: "gives up on a row that never settles", rivals: 100, change: func(spec *record.Spec) { spec.Style.View = appended(spec.Style.View) }, fails: true, want: record.Style{Label: "old", Font: record.FontText, TitleFrom: record.TitleFromThread, View: &eight}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestAConflictingWriteReadsTheBranchAgain(t *testing.T) {
	w := newWorld()
	w.addRepo()
	key := w.addWorktree(wtPath, "old").Spec.Key
	w.worktrees = []folderrepo.Worktree{{Path: wtPath, Branch: "feat"}}
	w.rivals = []func(w *world){func(w *world) {
		w.worktrees = []folderrepo.Worktree{{Path: wtPath, Branch: "renamed"}}
		w.rewrite(key, func(spec *record.Spec) { spec.Style.Label = "renamed" })
	}}
	requireNoError(t, w.service().Refresh(space, key))
	requireText(t, w.folders[key].Spec.Style.Label, "renamed")
}

func TestAConflictOnARemovedRowWritesNothing(t *testing.T) {
	w := newWorld()
	w.addRepo()
	key := w.addWorktree(wtPath, "old").Spec.Key
	w.worktrees = []folderrepo.Worktree{{Path: wtPath, Branch: "feat"}}
	w.rivals = []func(w *world){func(w *world) { delete(w.folders, key) }}
	requireNoError(t, w.opened())
	if _, found := w.folders[key]; found || len(w.upserts) != 0 {
		t.Fatalf("upserts = %v", w.upserts)
	}
}

const (
	space    = "space-1"
	repoRoot = "/work/app"
	wtPath   = "/home/u/.crowbar/spaces/space-1/git/feat.1"
)

type world struct {
	folders   map[string]store.Entry
	removed   []string
	upserts   []record.Spec
	refreshed []string
	present   map[string]bool
	stats     map[string]int
	worktrees []folderrepo.Worktree
	locked    map[string]bool
	verifyErr error
	statErr   error
	offered   []offer
	listErr   error
	syncs     func(key string)
	marks     map[string]map[string]string
	waiting   []string
	busiest   int
	rivals    []func(w *world)
}

func newWorld() *world {
	return &world{
		folders: map[string]store.Entry{},
		present: map[string]bool{},
		stats:   map[string]int{},
		locked:  map[string]bool{},
		marks:   map[string]map[string]string{},
	}
}

func (w *world) deps() folder.Deps {
	return folder.Deps{
		Listing:   w,
		Upserts:   w,
		Removals:  w,
		Git:       w,
		Locks:     w,
		Paths:     w,
		Refresher: w,
		Rows:      w,
		Drift:     drift.New(drift.Deps{Refs: w, Indexes: w, Seen: w}),
		Errands:   w,
	}
}

func (w *world) Tips(
	string,
	[]string,
) (
	commits map[string]string,
	err error,
) {
	return map[string]string{}, nil
}

func (w *world) Written(string) (at uint64) {
	return 0
}

func (w *world) Load(repository string) (
	marks map[string]string,
	err error,
) {
	return w.marks[repository], nil
}

func (w *world) Save(
	repository string,
	marks map[string]string,
) error {
	w.marks[repository] = marks
	return nil
}

func (w *world) Spread(
	name string,
	_ string,
	keys []string,
) error {
	if name != "fs.changed" {
		return fmt.Errorf("spread %s", name)
	}
	for _, key := range keys {
		if !slices.Contains(w.waiting, key) {
			w.waiting = append(w.waiting, key)
		}
	}
	return nil
}

func (w *world) opened() error {
	return errors.Join(w.event("space.opened", ""), w.settle())
}

func (w *world) signalled(key string) error {
	return errors.Join(w.event("fs.changed", key), w.settle())
}

func (w *world) settle() (err error) {
	for len(w.waiting) > 0 {
		next := w.waiting[0]
		w.waiting = w.waiting[1:]
		err = errors.Join(err, w.event("fs.changed", next))
	}
	return err
}

func (w *world) event(
	name string,
	key string,
) error {
	before := len(w.refreshed)
	err := w.service().Events()[name](invocation.Call{SpaceID: space, FolderKey: key}, invocation.Event{Name: name})
	w.busiest = max(w.busiest, len(w.refreshed)-before)
	return err
}

func (w *world) service() folder.Service {
	return folder.New(w.deps())
}

func (w *world) add(
	key string,
	spec record.Spec,
) (
	stored store.Entry,
) {
	spec.Key = key
	stored = store.Entry{ID: key + "#id", Rev: 1, Spec: spec}
	w.folders[key] = stored
	return stored
}

func (w *world) addRepo() store.Entry {
	path := repoRoot
	w.present[path] = true
	return w.add(owner.RepoKey(repoRoot), record.Spec{
		Path:  &path,
		State: record.State{Phase: record.PhaseReady},
		Style: record.Style{Label: "app", Font: record.FontMono},
	})
}

func (w *world) addWorktree(
	wt string,
	label string,
) store.Entry {
	path := wt
	w.present[path] = true
	return w.add(owner.WorktreeKey(repoRoot, wt), record.Spec{
		Path:  &path,
		State: record.State{Phase: record.PhaseReady},
		Style: record.Style{Label: label, Font: record.FontText, TitleFrom: record.TitleFromThread},
	})
}

func (w *world) List(string) (
	folders []store.Entry,
	err error,
) {
	keys := slices.Sorted(maps.Keys(w.folders))
	for _, key := range keys {
		folders = append(folders, w.folders[key])
	}
	return folders, nil
}

func (w *world) Upsert(
	_ string,
	spec record.Spec,
	rev uint64,
) (
	stored store.Entry,
	err error,
) {
	if len(w.rivals) > 0 {
		rival := w.rivals[0]
		w.rivals = w.rivals[1:]
		rival(w)
	}
	current := w.folders[spec.Key]
	if current.Rev != rev {
		return store.Entry{}, failure.ConflictError{Cause: errStaleRev}
	}
	w.upserts = append(w.upserts, spec)
	stored = store.Entry{ID: current.ID, Rev: rev + 1, Detached: current.Detached, Spec: spec}
	w.folders[spec.Key] = stored
	return stored, nil
}

func (w *world) Remove(
	_ string,
	key string,
) error {
	w.removed = append(w.removed, key)
	delete(w.folders, key)
	return nil
}

func (w *world) Verify(string) error {
	return w.verifyErr
}

func (w *world) Worktrees(string) (
	worktrees []folderrepo.Worktree,
	err error,
) {
	return slices.Clone(w.worktrees), w.listErr
}

func (w *world) Locked(ownerKey string) (
	locked bool,
	err error,
) {
	return w.locked[ownerKey], nil
}

func (w *world) Exists(target string) (
	exists bool,
	err error,
) {
	w.stats[target]++
	return w.present[target], w.statErr
}

func (w *world) Refresh(
	_ string,
	target store.Entry,
) error {
	w.refreshed = append(w.refreshed, target.Spec.Key)
	if w.syncs != nil {
		w.syncs(target.Spec.Key)
	}
	return nil
}

type offer struct {
	key    string
	spec   record.Spec
	listed []folderrepo.Worktree
	perRow bool
}

func (w *world) Offer(
	_ string,
	stored store.Entry,
) {
	w.offered = append(w.offered, offer{key: stored.Spec.Key, spec: stored.Spec, perRow: true})
}

func (w *world) OfferListed(
	_ string,
	stored store.Entry,
	listed []folderrepo.Worktree,
) {
	w.offered = append(w.offered, offer{key: stored.Spec.Key, spec: stored.Spec, listed: listed})
}

func (w *world) offeredKeys() (keys []string) {
	for _, made := range w.offered {
		keys = append(keys, made.key)
	}
	slices.Sort(keys)
	return keys
}

type offerCase struct {
	name    string
	arrange func(w *world)
}

func (tc offerCase) run(t *testing.T) {
	w := newWorld()
	w.addRepo()
	w.addWorktree(wtPath, "feat")
	w.add(owner.BranchKey(repoRoot, "dev"), record.Spec{State: record.State{Phase: record.PhaseFailed}})
	w.worktrees = []folderrepo.Worktree{{Path: wtPath, Branch: "feat"}}
	tc.arrange(w)
	requireNoError(t, w.opened())
	want := []string{owner.RepoKey(repoRoot), owner.BranchKey(repoRoot, "dev"), owner.WorktreeKey(repoRoot, wtPath)}
	slices.Sort(want)
	if got := w.offeredKeys(); !slices.Equal(got, want) {
		t.Fatalf("offered = %v, want %v", got, want)
	}
}

func unchanged(*world) {}

func TestOpeningASpaceOffersEveryRow(t *testing.T) {
	cases := []offerCase{
		{name: "unchanged rows", arrange: unchanged},
		{name: "a folder that is no repository", arrange: func(w *world) { w.verifyErr = failure.NotRepositoryError{Dir: repoRoot} }},
		{name: "git denied", arrange: func(w *world) {
			w.verifyErr, w.listErr = failure.DeniedError{Op: "process"}, failure.DeniedError{Op: "process"}
		}},
		{name: "the path check denied", arrange: func(w *world) { w.statErr = failure.DeniedError{Op: "fs"} }},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type syncedCase struct {
	name string
	lock bool
	font record.Font
}

func (tc syncedCase) run(t *testing.T) {
	w := newWorld()
	w.addRepo()
	key := w.addWorktree(wtPath, "old").Spec.Key
	w.locked[key] = !tc.lock
	w.syncs = func(synced string) { w.locked[synced] = tc.lock }
	w.worktrees = []folderrepo.Worktree{{Path: wtPath, Branch: "feat"}}
	requireNoError(t, w.service().Refresh(space, key))
	want := []offer{{key: key, spec: w.folders[key].Spec, listed: w.worktrees}}
	if !reflect.DeepEqual(w.offered, want) {
		t.Fatalf("offered = %+v, want %+v", w.offered, want)
	}
	if got := w.folders[key].Spec.Style; got.Font != tc.font || got.Label != "feat" {
		t.Fatalf("style = %+v", got)
	}
}

func TestRefreshRestylesAndOffersTheLockTheRefresherSynced(t *testing.T) {
	cases := []syncedCase{
		{name: "newly locked", lock: true, font: record.FontMono},
		{name: "newly unlocked", lock: false, font: record.FontText},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestDeniedErrorNamesTheOperationAndSurvivesWrapping(t *testing.T) {
	wrapped := fmt.Errorf("outer: %w", failure.DeniedError{Op: "process"})
	var denied failure.DeniedError
	if !errors.As(wrapped, &denied) {
		t.Fatal("not matched through wrapping")
	}
	requireText(t, denied.Error(), "folder: process: denied")
}

func TestNotRepositoryErrorNamesTheDirectory(t *testing.T) {
	requireText(t, failure.NotRepositoryError{Dir: "/x"}.Error(), "folder: /x: not a git repository")
}

const (
	appRoot  = "/work/app"
	deepPath = "/home/u/.crowbar/spaces/s/git/feat.1"
)

func TestKeysRoundTrip(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		owner owner.Owner
	}{
		{"repo", owner.RepoKey(appRoot), owner.Owner{Kind: owner.KindRepo, Root: appRoot}},
		{"worktree", owner.WorktreeKey(appRoot, deepPath), owner.Owner{Kind: owner.KindWorktree, Root: appRoot, Path: deepPath}},
		{"placeholder", owner.BranchKey(appRoot, "release/1.0"), owner.Owner{Kind: owner.KindPlaceholder, Root: appRoot, Branch: "release/1.0"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			requireOwner(t, test.key, test.owner)
		})
	}
}

func requireOwner(
	t *testing.T,
	key string,
	want owner.Owner,
) {
	t.Helper()
	ownerKey, found := owner.ParseKey(key)
	if !found || ownerKey != want {
		t.Fatalf("ParseKey(%q) = %+v, %v; want %+v", key, ownerKey, found, want)
	}
}

func TestKeyFormats(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want string
	}{
		{"repo", owner.RepoKey("/r"), "repo:/r"},
		{"worktree", owner.WorktreeKey("/r", "/w"), "repo:/r/wt:/w"},
		{"branch", owner.BranchKey("/r", "main"), "repo:/r/branch:main"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			requireText(t, test.got, test.want)
		})
	}
}

func requireText(
	t *testing.T,
	got string,
	want string,
) {
	t.Helper()
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestParseKeyRejectsForeignKeys(t *testing.T) {
	for _, key := range []string{"", "user:folder", "wt:/x"} {
		t.Run(key, func(t *testing.T) {
			requireForeign(t, key)
		})
	}
}

func requireForeign(
	t *testing.T,
	key string,
) {
	t.Helper()
	if _, found := owner.ParseKey(key); found {
		t.Fatalf("ParseKey(%q) found", key)
	}
}

func TestRefreshWritesTheRevisionLeftByWhatRanDuringIt(t *testing.T) {
	w := newWorld()
	w.addRepo()
	key := w.addWorktree(wtPath, "old").Spec.Key
	w.worktrees = []folderrepo.Worktree{{Path: wtPath, Branch: "feat"}}
	w.locked[key] = true
	w.syncs = func(synced string) {
		stored := w.folders[synced]
		subtext := "written meanwhile"
		stored.Spec.Style.Subtext = &subtext
		stored.Rev++
		w.folders[synced] = stored
	}
	requireNoError(t, w.service().Refresh(space, key))
	got := w.folders[key].Spec.Style
	kept := got.Subtext != nil && *got.Subtext == "written meanwhile"
	restyled := got.Font == record.FontMono && got.Label == "feat"
	if !restyled || !kept {
		t.Fatalf("style = %+v", got)
	}
}
