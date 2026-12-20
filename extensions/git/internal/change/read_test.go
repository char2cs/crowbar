package change_test

import (
	"errors"
	"reflect"
	"testing"

	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	porcelain "github.com/char2cs/crowbar/extensions/git/internal/status/porcelain"

	"github.com/char2cs/crowbar/extensions/git/internal/change"
	changepayload "github.com/char2cs/crowbar/extensions/git/internal/change/payload"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/summary"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/pull"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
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
	w.summaries = []summary.Summary{
		{Path: "a.ts", Status: summary.StatusModified, Additions: 3, Deletions: 1},
		{Path: "b.ts", Status: summary.StatusAdded, Additions: 4, Uncommitted: true},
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
	folder := w.folders[childKey]
	folder.Merging = true
	w.folders[childKey] = folder
	if got := read(t, w, childKey).Merge.Work; got != changepayload.WorkMerging {
		t.Fatalf("work = %q", got)
	}
}

func TestPayloadFixtureMatchesTheChangesPanelStatus(t *testing.T) {
	w := newWorld()
	w.summaries = []summary.Summary{{Path: "src/a.ts", OldPath: "src/b.ts", Status: summary.StatusRenamed, Additions: 2, Deletions: 1}}
	encoded, err := codec.EncodeJSON(read(t, w, childKey))
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"branch":"feature","parent":"main","files":[{"path":"src/a.ts","status":"renamed","added":2,"deleted":1,"signature":"R|src/b.ts|2|1"}],"threads":{},"merge":{"parent":"main","merged":false,"strategy":"merge","blocked":null,"uncommitted":[],"work":"idle","working":null,"error":null},"error":null}`
	if string(encoded) != want {
		t.Fatalf("json = %s\nwant   %s", encoded, want)
	}
}
