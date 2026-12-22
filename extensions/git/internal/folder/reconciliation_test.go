package folder_test

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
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
	current := w.folders[spec.Key]
	if current.Rev != rev {
		return store.Entry{}, failure.RefusedError{Reason: "stale"}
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
	target store.Entry,
) error {
	w.refreshed = append(w.refreshed, target.Spec.Key)
	return nil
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
