package change_test

import (
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/status"

	"github.com/char2cs/crowbar/extensions/git/internal/change"
	"github.com/char2cs/crowbar/extensions/git/internal/change/folder"
	changepayload "github.com/char2cs/crowbar/extensions/git/internal/change/payload"
	diffsummary "github.com/char2cs/crowbar/extensions/git/internal/diff/summary"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/pull"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	discussion "github.com/char2cs/crowbar/extensions/git/internal/review/discussion"
	porcelain "github.com/char2cs/crowbar/extensions/git/internal/status/porcelain"
)

func read(
	t *testing.T,
	w *world,
	key string,
) changepayload.Payload {
	t.Helper()
	payload, err := w.service().Read(change.Request{Space: space, Key: key})
	if err != nil {
		t.Fatalf("Read(%s) error: %v", key, err)
	}
	return payload
}

func text(value *string) string {
	if value == nil {
		return "<nil>"
	}
	return *value
}

func TestReadWorktreeComposesEveryOwnersRead(t *testing.T) {
	w := newWorld()
	w.strategy = scope.StrategySquash
	w.summaries = []diffsummary.Summary{
		{Path: "a.ts", Status: diffsummary.StatusModified, Additions: 3, Deletions: 1},
		{Path: "b.ts", Status: diffsummary.StatusAdded, Additions: 4, Uncommitted: true},
	}
	payload := read(t, w, childKey)
	want := changepayload.Payload{
		Branch: childName,
		Parent: ptr(parentName),
		Files: []changepayload.File{
			{Path: "a.ts", Status: "modified", Added: 3, Deleted: 1, Signature: "M||3|1"},
			{Path: "b.ts", Status: "added", Added: 4, Signature: "A||4|0"},
		},
		Threads: map[string]int{},
		Merge: &changepayload.MergeBox{
			Parent:      ptr(parentName),
			Strategy:    scope.StrategySquash,
			Blocked:     ptr("1 uncommitted change — commit them first."),
			Uncommitted: []string{"b.ts"},
			Work:        changepayload.WorkIdle,
		},
	}
	if !reflect.DeepEqual(payload, want) {
		t.Fatalf("payload = %+v\nwant     %+v", payload, want)
	}
	sameBase := reflect.DeepEqual(w.bases, []string{parentName})
	sameRef := reflect.DeepEqual(w.diffRefs, []string{forkCommit})
	if !sameBase || !sameRef {
		t.Fatalf("bases = %v, refs = %v", w.bases, w.diffRefs)
	}
}

func TestReadWithoutForkPointDiffsAgainstHead(t *testing.T) {
	w := newWorld()
	w.point = porcelain.ForkPoint{}
	read(t, w, childKey)
	if !reflect.DeepEqual(w.diffRefs, []string{"HEAD"}) {
		t.Fatalf("refs = %v", w.diffRefs)
	}
}

func TestReadRepoHasNoMergeBox(t *testing.T) {
	w := newWorld()
	w.snap = porcelain.Snapshot{Branch: parentName}
	payload := read(t, w, repoKey)
	noMerge := payload.Merge == nil && payload.Parent == nil
	if !noMerge || payload.Branch != parentName {
		t.Fatalf("payload = %+v", payload)
	}
	if !reflect.DeepEqual(w.bases, []string{""}) {
		t.Fatalf("bases = %v", w.bases)
	}
}

func TestReadRefusesRowsWithoutAWorktree(t *testing.T) {
	for name, key := range map[string]string{"placeholder": holderKey, "unknown": "wt:none"} {
		t.Run(name, func(t *testing.T) {
			_, err := newWorld().service().Read(change.Request{Space: space, Key: key})
			requireRefused(t, err)
		})
	}
}

func requireRefused(
	t *testing.T,
	err error,
) {
	t.Helper()
	if problem.AsError(err).Kind != problem.KindRefused {
		t.Fatalf("err = %v", err)
	}
}

func TestReadFolderFaultsFail(t *testing.T) {
	for _, fault := range []string{"find", "parent"} {
		t.Run(fault, func(t *testing.T) { requireFailure(t, fault) })
	}
}

func requireFailure(
	t *testing.T,
	fault string,
) {
	t.Helper()
	w := newWorld()
	w.faults[fault] = errors.New("boom")
	_, err := w.service().Read(change.Request{Space: space, Key: childKey})
	if !errors.Is(err, w.faults[fault]) {
		t.Fatalf("err = %v", err)
	}
}

func TestReadGitFaultsBecomeThePanelError(t *testing.T) {
	for _, fault := range []string{"status", "fork", "files", "threads", "strategy"} {
		t.Run(fault, func(t *testing.T) { requireUnreadable(t, fault) })
	}
}

func requireUnreadable(
	t *testing.T,
	fault string,
) {
	t.Helper()
	w := newWorld()
	w.faults[fault] = errors.New("boom")
	payload := read(t, w, childKey)
	hasReason := payload.Error != nil
	empty := payload.Merge == nil && len(payload.Files) == 0
	if !hasReason || !empty {
		t.Fatalf("payload = %+v", payload)
	}
	if payload.Branch != childName || payload.Threads == nil {
		t.Fatalf("payload = %+v", payload)
	}
}

type mergedCase struct {
	name   string
	pull   *pull.PRInfo
	fault  error
	merged bool
	warns  int
}

func TestReadMergedFollowsThePullRequest(t *testing.T) {
	cases := []mergedCase{
		{name: "none"},
		{name: "open", pull: &pull.PRInfo{Status: "open"}},
		{name: "merged", pull: &pull.PRInfo{Status: "merged"}, merged: true},
		{name: "lookup fails", fault: errors.New("offline"), warns: 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { requireMerged(t, c) })
	}
}

func requireMerged(
	t *testing.T,
	c mergedCase,
) {
	t.Helper()
	w := newWorld()
	w.pull = c.pull
	w.faults["pull"] = c.fault
	payload := read(t, w, childKey)
	if payload.Merge.Merged != c.merged || len(w.warns) != c.warns {
		t.Fatalf("merged = %v, warns = %v", payload.Merge.Merged, w.warns)
	}
}

func TestReadWorkIsMergingWhileTheFolderMerges(t *testing.T) {
	w := newWorld()
	member := w.folders[childKey]
	member.Merging = true
	w.folders[childKey] = member
	if got := read(t, w, childKey).Merge.Work; got != changepayload.WorkMerging {
		t.Fatalf("work = %q", got)
	}
}

func TestPayloadFixtureMatchesTheChangesPanelStatus(t *testing.T) {
	w := newWorld()
	w.summaries = []diffsummary.Summary{{Path: "src/a.ts", OldPath: "src/b.ts", Status: diffsummary.StatusRenamed, Additions: 2, Deletions: 1}}
	encoded, err := codec.EncodeJSON(read(t, w, childKey))
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"branch":"feature","title":"","parent":"main","files":[{"path":"src/a.ts","status":"renamed","added":2,"deleted":1,"signature":"R|src/b.ts|2|1"}],"threads":{},"merge":{"parent":"main","merged":false,"strategy":"merge","blocked":null,"uncommitted":[],"work":"idle","working":null,"error":null},"error":null}`
	if string(encoded) != want {
		t.Fatalf("json = %s\nwant   %s", encoded, want)
	}
}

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
	clashes   bool
	asked     []string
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

func (w *world) service() change.Service {
	return change.New(change.Deps{
		Folders:    w,
		Status:     w,
		Diff:       w,
		Threads:    w,
		Titles:     titles{world: w},
		Strategies: w,
		Pulls:      w,
		Logger:     w,
	})
}

func (w *world) Find(
	_ string,
	key string,
) (
	member folder.Folder,
	found bool,
	err error,
) {
	member, found = w.folders[key]
	return member, found, w.faults["find"]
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

func (w *world) RevParse(
	_ string,
	rev string,
) (
	commit string,
	err error,
) {
	return rev, w.faults["revision"]
}

func (w *world) Conflicts(
	_ string,
	_ string,
) (
	clashes bool,
	err error,
) {
	w.asked = append(w.asked, "merging")
	return w.clashes, w.faults["conflicts"]
}

func (w *world) RebaseConflicts(
	_ string,
	_ string,
) (
	clashes bool,
	err error,
) {
	w.asked = append(w.asked, "rebasing")
	return w.clashes, w.faults["conflicts"]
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
		want    changepayload.File
	}{
		{
			name:    "added",
			summary: diffsummary.Summary{Path: "a", Status: diffsummary.StatusAdded, Additions: 18},
			want:    changepayload.File{Path: "a", Status: "added", Added: 18, Signature: "A||18|0"},
		},
		{
			name:    "untracked reads as added",
			summary: diffsummary.Summary{Path: "a", Status: diffsummary.StatusUntracked, Additions: 3},
			want:    changepayload.File{Path: "a", Status: "added", Added: 3, Signature: "A||3|0"},
		},
		{
			name:    "deleted",
			summary: diffsummary.Summary{Path: "a", Status: diffsummary.StatusDeleted, Deletions: 9},
			want:    changepayload.File{Path: "a", Status: "deleted", Deleted: 9, Signature: "D||0|9"},
		},
		{
			name:    "renamed",
			summary: diffsummary.Summary{Path: "n", OldPath: "o", Status: diffsummary.StatusRenamed, Additions: 1, Deletions: 1},
			want:    changepayload.File{Path: "n", Status: "renamed", Added: 1, Deleted: 1, Signature: "R|o|1|1"},
		},
		{
			name:    "binary",
			summary: diffsummary.Summary{Path: "logo.png", Status: diffsummary.StatusModified, Additions: -1, Deletions: -1},
			want:    changepayload.File{Path: "logo.png", Status: "modified", Signature: "M||-1|-1"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { requireFile(t, c.summary, c.want) })
	}
}

func requireFile(
	t *testing.T,
	summary diffsummary.Summary,
	want changepayload.File,
) {
	t.Helper()
	w := newWorld()
	w.summaries = []diffsummary.Summary{summary}
	files := read(t, w, childKey).Files
	if !reflect.DeepEqual(files, []changepayload.File{want}) {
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
	clashes   bool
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
		{name: "conflicts with what the parent holds now", summaries: changed, clashes: true, want: "Conflicts with main — resolve them first."},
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
	w.clashes = c.clashes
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

func TestTheConflictCheckAnswersForTheStrategyThatWillRun(t *testing.T) {
	cases := map[scope.Strategy]string{scope.StrategyMerge: "merging", scope.StrategySquash: "merging", scope.StrategyRebase: "rebasing"}
	for strategy, want := range cases {
		w := newWorld()
		w.strategy = strategy
		read(t, w, childKey)
		if !reflect.DeepEqual(w.asked, []string{want}) {
			t.Fatalf("%s asked %v, want %s", strategy, w.asked, want)
		}
	}
}

func TestAParentThatIsGoneIsNotAskedForConflicts(t *testing.T) {
	w := newWorld()
	w.summaries = []diffsummary.Summary{{Path: "a", Status: diffsummary.StatusModified}}
	w.point = porcelain.ForkPoint{HasCommits: true}
	w.clashes = true
	w.faults["revision"] = fmt.Errorf("rev-parse: %w", status.ErrRevisionNotFound)

	payload := read(t, w, childKey)

	if len(w.asked) != 0 || text(payload.Merge.Blocked) != "<nil>" {
		t.Fatalf("asked = %v, blocked = %q", w.asked, text(payload.Merge.Blocked))
	}
}
