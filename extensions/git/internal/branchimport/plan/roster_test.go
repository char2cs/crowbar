package plan_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/branchimport/plan"
	folderowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
)

type branchOfCase struct {
	name  string
	owner folderowner.Owner
	want  string
}

func TestBranchOf(t *testing.T) {
	spec := record.Spec{Style: record.Style{Label: "labelled"}}
	tests := []branchOfCase{
		{name: "placeholder", owner: folderowner.Owner{Kind: folderowner.KindPlaceholder, Branch: "feat"}, want: "feat"},
		{name: "worktree", owner: folderowner.Owner{Kind: folderowner.KindWorktree}, want: "labelled"},
		{name: "repo", owner: folderowner.Owner{Kind: folderowner.KindRepo}, want: ""},
	}
	verify := func(
		t *testing.T,
		tc branchOfCase,
	) {
		t.Helper()
		if got := plan.BranchOf(tc.owner, spec); got != tc.want {
			t.Fatalf("BranchOf = %q, want %q", got, tc.want)
		}
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			verify(t, tc)
		})
	}
}

func TestRosterAddIndexesByKeyAndBranch(t *testing.T) {
	roster := plan.Roster{ByBranch: map[string]string{}, ByKey: map[string]store.Entry{}}
	roster.Add(folderowner.Owner{Kind: folderowner.KindPlaceholder, Branch: "feat"}, store.Entry{Spec: record.Spec{Key: "k1"}})
	roster.Add(folderowner.Owner{Kind: folderowner.KindRepo}, store.Entry{Spec: record.Spec{Key: "k2"}})
	if len(roster.ByKey) != 2 || roster.ByBranch["feat"] != "k1" {
		t.Fatalf("roster = %+v", roster)
	}
	if got := roster.Branches(); !slices.Equal(got, []string{"feat"}) {
		t.Fatalf("Branches = %v", got)
	}
}

func TestRosterOfKeepsOnlyTheRowsOfItsRepository(t *testing.T) {
	branch := store.Entry{Spec: record.Spec{Key: folderowner.BranchKey("/work/app", "feat")}}
	elsewhere := store.Entry{Spec: record.Spec{Key: folderowner.BranchKey("/work/web", "feat")}}
	foreign := store.Entry{Spec: record.Spec{Key: "notes"}}
	roster := plan.RosterOf([]store.Entry{branch, elsewhere, foreign}, "/work/app")
	if len(roster.ByKey) != 1 || roster.ByBranch["feat"] != branch.Spec.Key {
		t.Fatalf("roster = %+v", roster)
	}
}
