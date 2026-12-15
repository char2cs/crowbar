package change_test

import (
	"testing"

	changes "github.com/char2cs/crowbar/extensions/git/internal/changes"
	"github.com/char2cs/crowbar/extensions/git/internal/diff"
	"github.com/char2cs/crowbar/extensions/git/internal/review"
	"github.com/char2cs/crowbar/extensions/git/internal/status"
)

type blockedCase struct {
	name      string
	summaries []diff.Summary
	threads   []review.Thread
	conflict  bool
	locked    bool
	orphan    bool
	want      string
}

func TestBlockedReasonFollowsDevelopsPriority(t *testing.T) {
	changed := []diff.Summary{{Path: "a", Status: diff.StatusModified}}
	dirty := []diff.Summary{
		{Path: "a", Status: diff.StatusModified, Uncommitted: true},
		{Path: "b", Status: diff.StatusModified, Uncommitted: true},
	}
	open := []review.Thread{{ID: "1", FilePath: "a", Status: review.StatusOpen}}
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
		w.snap = status.Snapshot{Branch: childName, Conflicts: []string{"a"}}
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

func lockedParent(parent changes.Folder) changes.Folder {
	parent.Locked = true
	return parent
}
