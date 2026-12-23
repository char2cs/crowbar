package folder_test

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/failure"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	folderrepo "github.com/char2cs/crowbar/extensions/git/internal/folder/repo"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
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
	w.worktrees = []folderrepo.Worktree{{Path: wtPath, Branch: "feat"}}
	requireNoError(t, w.service().Reconcile(space))
	if got := len(w.removed) == 1; got != test.removed {
		t.Fatalf("removed = %v, want %v", w.removed, test.removed)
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
	requireNoError(t, w.service().Reconcile(space))
	if len(w.folders) != 1 {
		t.Fatalf("folders = %v", w.folders)
	}
}

func TestReconcileMissingGrantRemovesNothing(t *testing.T) {
	tests := []struct {
		name string
		set  func(w *world)
	}{
		{"process denied", func(w *world) { w.verifyErr = failure.DeniedError{Op: "process"} }},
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
	requireNoError(t, w.service().Reconcile(space))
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
	requireNoError(t, w.service().Reconcile(space))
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
	requireNoError(t, w.service().Reconcile(space))
	if got := w.folders[repo.Spec.Key].Spec.State.Phase; got != record.PhaseReady {
		t.Fatalf("phase = %v", got)
	}
}

func TestReconcileReportsOtherVerifyFailures(t *testing.T) {
	w := newWorld()
	w.addRepo()
	w.verifyErr = errors.New("boom")
	if err := w.service().Reconcile(space); err == nil {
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
	requireNoError(t, w.service().Reconcile(space))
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
	requireNoError(t, w.service().Reconcile(space))
	requireText(t, w.folders[key].Spec.Style.Label, "main")
}

func TestReconcileLeavesBusyFolderStyleAlone(t *testing.T) {
	w := newWorld()
	w.addRepo()
	key := owner.WorktreeKey(repoRoot, wtPath)
	stored := w.addWorktree(wtPath, "old")
	stored.Spec.State = record.State{Phase: record.PhaseBusy, Detail: "Creating worktree"}
	w.folders[key] = stored
	w.worktrees = []folderrepo.Worktree{{Path: wtPath, Branch: "new"}}
	requireNoError(t, w.service().Reconcile(space))
	requireText(t, w.folders[key].Spec.Style.Label, "old")
}

func TestReconcileIgnoresUserFolders(t *testing.T) {
	w := newWorld()
	w.add("user-folder", record.Spec{})
	requireNoError(t, w.service().Reconcile(space))
	if len(w.upserts) != 0 || len(w.removed) != 0 {
		t.Fatalf("touched user folder: %v %v", w.upserts, w.removed)
	}
}

func TestReconcileRepoTouchesOnlyThatRepository(t *testing.T) {
	w := newWorld()
	w.addRepo()
	otherRoot := "/work/other"
	otherWorktree := "/work/other-wt"
	w.present[otherRoot] = true
	other := w.add(owner.RepoKey(otherRoot), record.Spec{
		Path:  &otherRoot,
		State: record.State{Phase: record.PhaseReady},
	})
	w.folders[other.Spec.Key] = other
	path := otherWorktree
	w.folders[owner.WorktreeKey(otherRoot, otherWorktree)] = store.Entry{
		ID:  "other-wt#id",
		Rev: 1,
		Spec: record.Spec{
			Key:   owner.WorktreeKey(otherRoot, otherWorktree),
			Path:  &path,
			State: record.State{Phase: record.PhaseReady},
		},
	}
	w.present[otherWorktree] = false
	w.worktrees = []folderrepo.Worktree{}
	requireNoError(t, w.service().ReconcileRepo(space, owner.RepoKey(repoRoot)))
	if len(w.removed) != 0 {
		t.Fatalf("removed = %v", w.removed)
	}
	requireNoError(t, w.service().ReconcileRepo(space, owner.RepoKey(otherRoot)))
	if len(w.removed) != 1 {
		t.Fatalf("removed = %v", w.removed)
	}
}

func TestRefreshRepoFansOutToEveryWorktree(t *testing.T) {
	w := newWorld()
	repo := w.addRepo()
	other := "/home/u/.crowbar/spaces/space-1/git/other.1"
	first := w.addWorktree(wtPath, "feat")
	second := w.addWorktree(other, "side")
	w.worktrees = []folderrepo.Worktree{
		{Path: wtPath, Branch: "feat-renamed"},
		{Path: other, Branch: "side"},
	}
	requireNoError(t, w.service().Refresh(space, repo.Spec.Key))
	want := []string{repo.Spec.Key, first.Spec.Key, second.Spec.Key}
	slices.Sort(want)
	got := slices.Clone(w.refreshed)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Fatalf("refreshed = %v, want %v", got, want)
	}
	if label := w.folders[first.Spec.Key].Spec.Style.Label; label != "feat-renamed" {
		t.Fatalf("label = %q", label)
	}
}

func TestRefreshOfARepoReadsTheSameListsHoweverManyWorktreesItHas(t *testing.T) {
	for _, worktrees := range []int{1, 40} {
		w := newWorld()
		repo := w.addRepo()
		for index := range worktrees {
			path := fmt.Sprintf("/trees/%d", index)
			w.addWorktree(path, "feat")
			w.worktrees = append(w.worktrees, folderrepo.Worktree{Path: path, Branch: "feat"})
		}
		requireNoError(t, w.service().Refresh(space, repo.Spec.Key))
		costs := []int{w.reads, w.batches, w.listings, len(w.refreshed)}
		if want := []int{2, 1, 1, worktrees + 1}; !slices.Equal(costs, want) {
			t.Fatalf("%d worktrees: folder reads, batches, worktree listings, refreshed = %v, want %v", worktrees, costs, want)
		}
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
	requireNoError(t, w.service().Refresh(space, sourceKey))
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
	requireNoError(t, w.service().Reconcile(space))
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
	patterns  map[string][]string
	refreshed []string
	files     map[string]string
	present   map[string]bool
	worktrees []folderrepo.Worktree
	locked    map[string]bool
	verifyErr error
	statErr   error
	pushErr   error
	offered   []offer
	listings  int
	reads     int
	batches   int
	syncs     func(key string)
	rivals    []func(w *world)
}

func newWorld() *world {
	return &world{
		folders:  map[string]store.Entry{},
		patterns: map[string][]string{},
		files:    map[string]string{},
		present:  map[string]bool{},
		locked:   map[string]bool{},
	}
}

func (w *world) deps() folder.Deps {
	return folder.Deps{
		Listing:   w,
		Upserts:   w,
		Removals:  w,
		Patterns:  w,
		Git:       w,
		Locks:     w,
		Paths:     w,
		Files:     w,
		Refresher: w,
		Rows:      w,
	}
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
	w.reads++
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

func (w *world) SetIgnorePatterns(
	_ string,
	key string,
	patterns []string,
) error {
	if w.pushErr != nil {
		return w.pushErr
	}
	w.patterns[key] = slices.Clone(patterns)
	return nil
}

func (w *world) Verify(string) error {
	return w.verifyErr
}

func (w *world) Worktrees(string) (
	worktrees []folderrepo.Worktree,
	err error,
) {
	w.listings++
	return w.worktrees, nil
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
	return w.present[target], w.statErr
}

func (w *world) ReadFile(target string) (
	content []byte,
	err error,
) {
	text, found := w.files[target]
	if !found {
		return nil, fs.ErrNotExist
	}
	return []byte(text), nil
}

func (w *world) ReadDir(dir string) (
	entries []folderrepo.Entry,
	err error,
) {
	seen := map[string]folderrepo.Entry{}
	for file := range w.files {
		rest, inside := strings.CutPrefix(file, dir+"/")
		if !inside {
			continue
		}
		name, _, nested := strings.Cut(rest, "/")
		seen[name] = folderrepo.Entry{Name: name, Dir: nested}
	}
	for _, name := range slices.Sorted(maps.Keys(seen)) {
		entries = append(entries, seen[name])
	}
	return entries, nil
}

func (w *world) Refresh(
	_ string,
	targets ...store.Entry,
) error {
	w.batches++
	for _, target := range targets {
		w.refreshed = append(w.refreshed, target.Spec.Key)
		if w.syncs != nil {
			w.syncs(target.Spec.Key)
		}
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
	pass    func(w *world) error
	lists   int
}

func (tc offerCase) run(t *testing.T) {
	w := newWorld()
	w.addRepo()
	w.addWorktree(wtPath, "feat")
	w.add(owner.BranchKey(repoRoot, "dev"), record.Spec{State: record.State{Phase: record.PhaseFailed}})
	w.worktrees = []folderrepo.Worktree{{Path: wtPath, Branch: "feat"}}
	tc.arrange(w)
	requireNoError(t, tc.pass(w))
	want := []string{owner.RepoKey(repoRoot), owner.BranchKey(repoRoot, "dev"), owner.WorktreeKey(repoRoot, wtPath)}
	slices.Sort(want)
	if got := w.offeredKeys(); !slices.Equal(got, want) {
		t.Fatalf("offered = %v, want %v", got, want)
	}
	if w.listings != tc.lists {
		t.Fatalf("listings = %d, want %d", w.listings, tc.lists)
	}
}

func unchanged(*world) {}

func reconciled(w *world) error {
	return w.service().Reconcile(space)
}

func refreshedRepo(w *world) error {
	return w.service().Refresh(space, owner.RepoKey(repoRoot))
}

func TestEveryPassOffersEveryMemberOnOneListing(t *testing.T) {
	notRepository := func(w *world) { w.verifyErr = failure.NotRepositoryError{Dir: repoRoot} }
	denied := func(w *world) { w.verifyErr = failure.DeniedError{Op: "process"} }
	cases := []offerCase{
		{name: "reconcile of unchanged rows", arrange: unchanged, pass: reconciled, lists: 1},
		{name: "refresh of unchanged rows", arrange: unchanged, pass: refreshedRepo, lists: 1},
		{name: "reconcile of a folder that is no repository", arrange: notRepository, pass: reconciled},
		{name: "reconcile with git denied", arrange: denied, pass: reconciled},
		{name: "reconcile with the path check denied", arrange: func(w *world) { w.statErr = failure.DeniedError{Op: "fs"} }, pass: reconciled, lists: 1},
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

func refusal() error {
	return failure.RefusedError{Reason: "outside fs grant"}
}

type ignoreCase struct {
	name  string
	files map[string]string
	want  []string
}

func TestIgnorePatternsFollowDevelopSources(t *testing.T) {
	tests := []ignoreCase{
		{
			name:  "root gitignore and exclude",
			files: map[string]string{repoRoot + "/.gitignore": "# c\n\nnode_modules/\n*.log\r\n", repoRoot + "/.git/info/exclude": "secret\n"},
			want:  []string{"secret", "node_modules/", "*.log", "!/.git/", "!/.git/**"},
		},
		{
			name:  "nested gitignore is rewritten",
			files: map[string]string{repoRoot + "/web/.gitignore": "dist\n/out\nsrc/gen\n!keep\n", repoRoot + "/a.txt": ""},
			want:  []string{"/web/**/dist", "/web/out", "/web/src/gen", "!/web/**/keep", "!/.git/", "!/.git/**"},
		},
		{
			name:  "ignored directories are not entered",
			files: map[string]string{repoRoot + "/.gitignore": "build/\n", repoRoot + "/build/.gitignore": "x\n"},
			want:  []string{"build/", "!/.git/", "!/.git/**"},
		},
		{
			name:  "nested ignore patterns skip nested directories",
			files: map[string]string{repoRoot + "/sub/.gitignore": "build/\n", repoRoot + "/sub/build/.gitignore": "x\n", repoRoot + "/sub/deep/build/.gitignore": "y\n"},
			want:  []string{"/sub/**/build/", "!/.git/", "!/.git/**"},
		},
		{
			name:  "double star patterns skip directories at any depth",
			files: map[string]string{repoRoot + "/.gitignore": "**/target/\n", repoRoot + "/a/b/target/.gitignore": "x\n"},
			want:  []string{"**/target/", "!/.git/", "!/.git/**"},
		},
		{
			name:  "git directory is not entered",
			files: map[string]string{repoRoot + "/.git/.gitignore": "x\n"},
			want:  []string{"!/.git/", "!/.git/**"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			runIgnore(t, test)
		})
	}
}

func runIgnore(
	t *testing.T,
	test ignoreCase,
) {
	t.Helper()
	w := newWorld()
	repo := w.addRepo()
	w.files = test.files
	requireNoError(t, w.service().Refresh(space, repo.Spec.Key))
	if got := w.patterns[repo.Spec.Key]; !slices.Equal(got, test.want) {
		t.Fatalf("patterns = %q, want %q", got, test.want)
	}
}

func TestIgnorePatternsPushedOnEveryRefresh(t *testing.T) {
	w := newWorld()
	repo := w.addRepo()
	w.files[repoRoot+"/.gitignore"] = "a\n"
	service := w.service()
	requireNoError(t, service.Refresh(space, repo.Spec.Key))
	delete(w.patterns, repo.Spec.Key)
	requireNoError(t, service.Refresh(space, repo.Spec.Key))
	if got := w.patterns[repo.Spec.Key]; len(got) == 0 {
		t.Fatal("unchanged patterns not pushed again after the engine dropped them")
	}
	w.files[repoRoot+"/.gitignore"] = "b\n"
	requireNoError(t, service.Refresh(space, repo.Spec.Key))
	requireText(t, w.patterns[repo.Spec.Key][0], "b")
}

func TestIgnorePatternsRefusedPushIsNotAnError(t *testing.T) {
	w := newWorld()
	repo := w.addRepo()
	w.pushErr = refusal()
	requireNoError(t, w.service().Refresh(space, repo.Spec.Key))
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

func TestRefusedErrorCarriesTheReason(t *testing.T) {
	requireText(t, failure.RefusedError{Reason: "outside grant"}.Error(), "folder: refused: outside grant")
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
