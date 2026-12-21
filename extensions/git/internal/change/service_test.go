package change_test

import (
	"reflect"
	"testing"

	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	discussion "github.com/char2cs/crowbar/extensions/git/internal/review/discussion"
	porcelain "github.com/char2cs/crowbar/extensions/git/internal/status/porcelain"

	"github.com/char2cs/crowbar/extensions/git/internal/change"
	"github.com/char2cs/crowbar/extensions/git/internal/change/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/change/payload"
	diffsummary "github.com/char2cs/crowbar/extensions/git/internal/diff/summary"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/pull"
)

const (
	space      = "space-1"
	repoKey    = "repo:/r"
	childKey   = "wt:child"
	parentKey  = "wt:parent"
	holderKey  = "ph:p"
	childPath  = "/w/child"
	childName  = "feature"
	parentName = "main"
	forkCommit = "abc123"
)

type world struct {
	folders   map[string]folder.Folder
	parents   map[string]folder.Folder
	snap      porcelain.Snapshot
	point     porcelain.ForkPoint
	summaries []diffsummary.Summary
	threads   []discussion.Thread
	strategy  scope.Strategy
	pull      *pull.PRInfo
	faults    map[string]error
	diffRefs  []string
	bases     []string
	warns     []string
}

func newWorld() *world {
	return &world{
		folders: map[string]folder.Folder{
			repoKey:   {Key: repoKey, Kind: folder.KindRepo, Path: "/r", Branch: parentName},
			childKey:  {Key: childKey, Kind: folder.KindWorktree, Path: childPath, Branch: childName},
			parentKey: {Key: parentKey, Kind: folder.KindWorktree, Path: "/w/parent", Branch: parentName},
			holderKey: {Key: holderKey, Kind: folder.KindPlaceholder, Branch: "later"},
		},
		parents:  map[string]folder.Folder{childKey: {Key: parentKey, Kind: folder.KindWorktree, Path: "/w/parent", Branch: parentName}},
		snap:     porcelain.Snapshot{Branch: childName},
		point:    porcelain.ForkPoint{Commit: forkCommit, HasCommits: true},
		strategy: scope.StrategyMerge,
		faults:   map[string]error{},
	}
}

func (w *world) service() *change.Service {
	return change.New(change.Deps{
		Folders:    w,
		Status:     w,
		Diff:       w,
		Threads:    w,
		Strategies: w,
		Pulls:      w,
		Logger:     w,
	})
}

func (w *world) Find(
	_ string,
	key string,
) (
	folder folder.Folder,
	found bool,
	err error,
) {
	folder, found = w.folders[key]
	return folder, found, w.faults["find"]
}

func (w *world) OwnedParent(
	_ string,
	key string,
) (
	parent folder.Folder,
	found bool,
	err error,
) {
	parent, found = w.parents[key]
	return parent, found, w.faults["parent"]
}

func (w *world) Read(
	_ string,
	base string,
) (
	snap porcelain.Snapshot,
	err error,
) {
	w.bases = append(w.bases, base)
	return w.snap, w.faults["status"]
}

func (w *world) ForkPoint(
	_ string,
	_ string,
) (
	point porcelain.ForkPoint,
	err error,
) {
	return w.point, w.faults["fork"]
}

func (w *world) Files(
	_ string,
	ref string,
) (
	files []diffsummary.Summary,
	err error,
) {
	w.diffRefs = append(w.diffRefs, ref)
	return w.summaries, w.faults["files"]
}

func (w *world) List(_ string) (
	threads []discussion.Thread,
	err error,
) {
	return w.threads, w.faults["threads"]
}

func (w *world) Strategy(_ string) (
	strategy scope.Strategy,
	err error,
) {
	return w.strategy, w.faults["strategy"]
}

func (w *world) PollOnView(
	_ string,
	_ string,
) (
	state pull.State,
	err error,
) {
	return pull.State{PR: w.pull}, w.faults["pull"]
}

func (w *world) Warn(message string) {
	w.warns = append(w.warns, message)
}

func ptr[T any](value T) *T {
	return &value
}

func TestReadWithoutOwnedParentHasNoParent(t *testing.T) {
	w := newWorld()
	delete(w.parents, childKey)
	payload := read(t, w, childKey)
	if payload.Parent != nil || payload.Merge.Parent != nil {
		t.Fatalf("payload = %+v", payload)
	}
	if got := text(payload.Merge.Blocked); got != "Nothing to merge yet — this branch has no changes." {
		t.Fatalf("blocked = %q", got)
	}
}

func TestReadBasesTheForkPointOnTheOwnedParentBranch(t *testing.T) {
	w := newWorld()
	payload := read(t, w, childKey)
	if text(payload.Parent) != parentName || !reflect.DeepEqual(w.bases, []string{parentName}) {
		t.Fatalf("parent = %s, bases = %v", text(payload.Parent), w.bases)
	}
}

func TestFilesCarryTheReviewsStatusCountsAndSignature(t *testing.T) {
	cases := []struct {
		name    string
		summary diffsummary.Summary
		want    payload.File
	}{
		{
			name:    "added",
			summary: diffsummary.Summary{Path: "a", Status: diffsummary.StatusAdded, Additions: 18},
			want:    payload.File{Path: "a", Status: "added", Added: 18, Signature: "A||18|0"},
		},
		{
			name:    "untracked reads as added",
			summary: diffsummary.Summary{Path: "a", Status: diffsummary.StatusUntracked, Additions: 3},
			want:    payload.File{Path: "a", Status: "added", Added: 3, Signature: "A||3|0"},
		},
		{
			name:    "deleted",
			summary: diffsummary.Summary{Path: "a", Status: diffsummary.StatusDeleted, Deletions: 9},
			want:    payload.File{Path: "a", Status: "deleted", Deleted: 9, Signature: "D||0|9"},
		},
		{
			name:    "renamed",
			summary: diffsummary.Summary{Path: "n", OldPath: "o", Status: diffsummary.StatusRenamed, Additions: 1, Deletions: 1},
			want:    payload.File{Path: "n", Status: "renamed", Added: 1, Deleted: 1, Signature: "R|o|1|1"},
		},
		{
			name:    "binary",
			summary: diffsummary.Summary{Path: "logo.png", Status: diffsummary.StatusModified, Additions: -1, Deletions: -1},
			want:    payload.File{Path: "logo.png", Status: "modified", Signature: "M||-1|-1"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { requireFile(t, c.summary, c.want) })
	}
}

func requireFile(
	t *testing.T,
	summary diffsummary.Summary,
	want payload.File,
) {
	t.Helper()
	w := newWorld()
	w.summaries = []diffsummary.Summary{summary}
	files := read(t, w, childKey).Files
	if !reflect.DeepEqual(files, []payload.File{want}) {
		t.Fatalf("files = %+v, want %+v", files, want)
	}
}

func TestUncommittedListsTheUncommittedPathsInOrder(t *testing.T) {
	w := newWorld()
	w.summaries = []diffsummary.Summary{
		{Path: "a", Status: diffsummary.StatusModified, Uncommitted: true},
		{Path: "b", Status: diffsummary.StatusModified},
		{Path: "c", Status: diffsummary.StatusUntracked, Uncommitted: true},
	}
	if got := read(t, w, childKey).Merge.Uncommitted; !reflect.DeepEqual(got, []string{"a", "c"}) {
		t.Fatalf("uncommitted = %v", got)
	}
}

type blockedCase struct {
	name      string
	summaries []diffsummary.Summary
	threads   []discussion.Thread
	conflict  bool
	locked    bool
	orphan    bool
	want      string
}

func TestBlockedReasonFollowsDevelopsPriority(t *testing.T) {
	changed := []diffsummary.Summary{{Path: "a", Status: diffsummary.StatusModified}}
	dirty := []diffsummary.Summary{
		{Path: "a", Status: diffsummary.StatusModified, Uncommitted: true},
		{Path: "b", Status: diffsummary.StatusModified, Uncommitted: true},
	}
	open := []discussion.Thread{{ID: "1", FilePath: "a", Status: discussion.StatusOpen}}
	cases := []blockedCase{
		{name: "mergeable", summaries: changed, want: "<nil>"},
		{name: "nothing", want: "Nothing to merge yet — this branch has no changes."},
		{name: "uncommitted", summaries: dirty, want: "2 uncommitted changes — commit them first."},
		{name: "no parent", summaries: changed, orphan: true, want: "This branch has no parent to merge into."},
		{name: "conflicts", summaries: changed, conflict: true, want: "Conflicts with main — resolve them first."},
		{name: "protected", summaries: changed, locked: true, want: "main is protected — open a pull request instead."},
		{name: "open thread", summaries: changed, threads: open, want: "1 open thread must be resolved before merging."},
		{name: "changes first", summaries: dirty, threads: open, locked: true, want: "2 uncommitted changes — commit them first."},
		{name: "parent before threads", summaries: changed, threads: open, locked: true, want: "main is protected — open a pull request instead."},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { requireBlocked(t, c) })
	}
}

func requireBlocked(
	t *testing.T,
	c blockedCase,
) {
	t.Helper()
	w := newWorld()
	w.summaries = c.summaries
	w.threads = c.threads
	if c.conflict {
		w.snap = porcelain.Snapshot{Branch: childName, Conflicts: []string{"a"}}
	}
	if c.locked {
		w.parents[childKey] = lockedParent(w.parents[childKey])
	}
	if c.orphan {
		delete(w.parents, childKey)
	}
	if got := text(read(t, w, childKey).Merge.Blocked); got != c.want {
		t.Fatalf("blocked = %q, want %q", got, c.want)
	}
}

func lockedParent(parent folder.Folder) folder.Folder {
	parent.Locked = true
	return parent
}

func TestThreadCountsAreOpenThreadsPerFile(t *testing.T) {
	w := newWorld()
	w.threads = []discussion.Thread{
		{ID: "1", FilePath: "a.ts", Status: discussion.StatusOpen},
		{ID: "2", FilePath: "a.ts", Status: discussion.StatusOpen},
		{ID: "3", FilePath: "a.ts", Status: discussion.StatusResolved},
		{ID: "4", FilePath: "b.ts", Status: discussion.StatusResolved},
		{ID: "5", FilePath: "c.ts", Status: discussion.StatusOpen},
		{ID: "6", Status: discussion.StatusOpen},
	}
	want := map[string]int{"a.ts": 2, "c.ts": 1}
	if got := read(t, w, childKey).Threads; !reflect.DeepEqual(got, want) {
		t.Fatalf("threads = %v, want %v", got, want)
	}
}
