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
	w.work.Uncommitted = 1
	payload := read(t, w, childKey)
	want := changepayload.Payload{
		Branch:  childName,
		Parent:  ptr(parentName),
		Threads: map[string]int{},
		Merge: &changepayload.MergeBox{
			Parent:      ptr(parentName),
			Strategy:    scope.StrategySquash,
			Blocked:     ptr("1 uncommitted change — commit them first."),
			Uncommitted: 1,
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
	w.work = porcelain.Work{Branch: parentName}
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
	for _, fault := range []string{"status", "fork", "changed", "threads", "strategy"} {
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
	if !hasReason || payload.Merge != nil {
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
	w.changed = true
	encoded, err := codec.EncodeJSON(read(t, w, childKey))
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"branch":"feature","title":"","parent":"main","threads":{},"merge":{"parent":"main","merged":false,"strategy":"merge","blocked":null,"uncommitted":0,"work":"idle","working":null,"error":null},"error":null}`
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
	folders  map[string]folder.Folder
	parents  map[string]folder.Folder
	work     porcelain.Work
	point    porcelain.ForkPoint
	changed  bool
	threads  []discussion.Thread
	strategy scope.Strategy
	pull     *pull.PRInfo
	clashes  bool
	asked    []string
	faults   map[string]error
	diffRefs []string
	bases    []string
	warns    []string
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
		work:     porcelain.Work{Branch: childName},
		point:    porcelain.ForkPoint{Commit: forkCommit, HasCommits: true},
		strategy: scope.StrategyMerge,
		faults:   map[string]error{},
	}
}

func (w *world) service() change.Service {
	return change.New(change.Deps{
		Folders:    w,
		Status:     w,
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

func (w *world) Work(string) (
	work porcelain.Work,
	err error,
) {
	return w.work, w.faults["status"]
}

func (w *world) Changed(
	_ string,
	commit string,
) (
	changed bool,
	err error,
) {
	w.diffRefs = append(w.diffRefs, commit)
	return w.changed, w.faults["changed"]
}

func (w *world) ForkPoint(
	_ string,
	base string,
) (
	point porcelain.ForkPoint,
	err error,
) {
	w.bases = append(w.bases, base)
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

type blockedCase struct {
	name     string
	dirty    int
	same     bool
	threads  []discussion.Thread
	conflict bool
	clashes  bool
	locked   bool
	orphan   bool
	want     string
}

func TestBlockedReasonFollowsDevelopsPriority(t *testing.T) {
	open := []discussion.Thread{{ID: "1", FilePath: "a", Status: discussion.StatusOpen}}
	cases := []blockedCase{
		{name: "mergeable", want: "<nil>"},
		{name: "nothing", same: true, want: "Nothing to merge yet — this branch has no changes."},
		{name: "uncommitted", dirty: 2, want: "2 uncommitted changes — commit them first."},
		{name: "no parent", orphan: true, want: "This branch has no parent to merge into."},
		{name: "conflicts", conflict: true, want: "Conflicts with main — resolve them first."},
		{name: "conflicts with what the parent holds now", clashes: true, want: "Conflicts with main — resolve them first."},
		{name: "protected", locked: true, want: "main is protected — open a pull request instead."},
		{name: "open thread", threads: open, want: "1 open thread must be resolved before merging."},
		{name: "changes first", dirty: 2, threads: open, locked: true, want: "2 uncommitted changes — commit them first."},
		{name: "parent before threads", threads: open, locked: true, want: "main is protected — open a pull request instead."},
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
	w.changed = !c.same
	w.work.Uncommitted = c.dirty
	w.work.Conflicted = c.conflict
	w.threads = c.threads
	w.clashes = c.clashes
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
	w.changed = true
	w.point = porcelain.ForkPoint{HasCommits: true}
	w.clashes = true
	w.faults["revision"] = fmt.Errorf("rev-parse: %w", status.ErrRevisionNotFound)

	payload := read(t, w, childKey)

	if len(w.asked) != 0 || text(payload.Merge.Blocked) != "<nil>" {
		t.Fatalf("asked = %v, blocked = %q", w.asked, text(payload.Merge.Blocked))
	}
}
