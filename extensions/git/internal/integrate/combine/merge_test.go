package combine_test

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/combine"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/fixture/combinefix"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/kind"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/plan"
)

type mergeRefusal struct {
	name    string
	key     string
	Chosen  scope.Strategy
	setup   func(*rootfix.World)
	refusal string
	Busy    bool
	failure error
}

func (tc mergeRefusal) run(t *testing.T) {
	w := rootfix.NewWorld()
	if tc.setup != nil {
		tc.setup(w)
	}
	_, err := w.Service().Merge(combine.MergeRequest{Space: rootfix.Space, Key: tc.key, Strategy: tc.Chosen})
	if !tc.matches(err) {
		t.Fatalf("err = %v, want refusal %q busy %v failure %v", err, tc.refusal, tc.Busy, tc.failure)
	}
	if w.DidWork() {
		t.Fatalf("a refused merge did work: ops=%d states=%v", w.Started, w.States)
	}
}

func (tc mergeRefusal) matches(err error) bool {
	if tc.Busy {
		return rootfix.IsBusy(err)
	}
	if tc.failure != nil {
		return errors.Is(err, tc.failure)
	}
	return rootfix.RefusedWith(err, tc.refusal)
}

func TestMergeRefuses(t *testing.T) {
	cases := []mergeRefusal{
		{name: "a locked parent", key: rootfix.UnderLock, refusal: "parent is locked"},
		{name: "a placeholder parent", key: rootfix.UnderHold, refusal: "parent branch is not yet provisioned"},
		{name: "a row with no parent", key: rootfix.RepoKey, refusal: "This row has no branch of its own."},
		{name: "an unknown row", key: "wt:none", refusal: "This row has no branch of its own."},
		{name: "a worktree with no parent", key: rootfix.LostKey, refusal: "This branch has no parent to merge into."},
		{
			name:    "a rebase of a branch that has children",
			key:     rootfix.AKey,
			Chosen:  scope.StrategyRebase,
			refusal: "rebase forbidden for non-leaf child",
		},
		{
			name: "a busy child",
			key:  rootfix.AKey,
			Busy: true,
			setup: func(w *rootfix.World) {
				w.Edit(rootfix.AKey, func(f *kind.Folder) { f.Busy = true })
			},
		},
		{
			name: "a busy parent",
			key:  rootfix.AKey,
			Busy: true,
			setup: func(w *rootfix.World) {
				w.Edit(rootfix.RepoKey, func(f *kind.Folder) { f.Busy = true })
			},
		},
		{name: "a stored strategy that cannot be read", key: rootfix.AKey, failure: rootfix.ErrBoom, setup: rootfix.Fault("strategy")},
		{name: "folders that cannot be listed", key: rootfix.AKey, failure: rootfix.ErrBoom, setup: rootfix.Fault("list")},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type mergeCase struct {
	name    string
	key     string
	parent  string
	Chosen  scope.Strategy
	Stored  scope.Strategy
	Outcome plan.Outcome
	want    plan.Strategy
	Note    string
}

func (tc mergeCase) run(t *testing.T) {
	w := rootfix.NewWorld()
	w.Outcome = tc.Outcome
	if tc.Stored != "" {
		w.Chosen = tc.Stored
	}
	result, err := w.Service().Merge(combine.MergeRequest{Space: rootfix.Space, Key: tc.key, Strategy: tc.Chosen})
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	want := combine.MergeResult{ConflictsPending: tc.Outcome.ConflictsPending, ParentTip: tc.Outcome.ParentTip}
	if result != want {
		t.Fatalf("result = %+v, want %+v", result, want)
	}
	if w.Operation.Kind != "git.merge" || w.Operation.Folder != tc.key {
		t.Fatalf("operation = %+v", w.Operation)
	}
	if want := rootfix.Saved(tc.key, tc.parent); w.Operation.State != want {
		t.Fatalf("saved state = %s, want %s", w.Operation.State, want)
	}
	combinefix.RequireFinished(t, w, tc.Note)
	wantStates := []string{tc.key + "=busy:Merging", tc.parent + "=busy:Merging", tc.key + "=ready:", tc.parent + "=ready:"}
	if !slices.Equal(w.States, wantStates) {
		t.Fatalf("states = %v, want %v", w.States, wantStates)
	}
	if len(w.Merges) != 1 || w.Merges[0].Strategy != tc.want {
		t.Fatalf("merges = %+v, want strategy %s", w.Merges, tc.want)
	}
}

func TestMerge(t *testing.T) {
	cases := []mergeCase{
		{
			name:    "uses the stored strategy",
			key:     rootfix.AKey,
			parent:  rootfix.RepoKey,
			Stored:  scope.StrategyMerge,
			Outcome: plan.Outcome{ParentTip: "tip"},
			want:    plan.StrategyMerge,
		},
		{
			name:    "an explicit strategy wins",
			key:     rootfix.CKey,
			parent:  rootfix.RepoKey,
			Chosen:  scope.StrategyRebase,
			Outcome: plan.Outcome{ParentTip: "tip"},
			want:    plan.StrategyRebase,
		},
		{
			name:    "resolves the parent through a user folder",
			key:     rootfix.UnderUser,
			parent:  rootfix.AKey,
			Outcome: plan.Outcome{ParentTip: "tip"},
			want:    plan.StrategySquash,
		},
		{
			name:    "a conflict finishes as conflicts pending",
			key:     rootfix.AKey,
			parent:  rootfix.RepoKey,
			Outcome: plan.Outcome{ConflictsPending: true},
			want:    plan.StrategySquash,
			Note:    "conflicts pending",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestMergeRequestsTheChildAndParentPaths(t *testing.T) {
	w := rootfix.NewWorld()
	if _, err := w.Service().Merge(combine.MergeRequest{Space: rootfix.Space, Key: rootfix.AKey}); err != nil {
		t.Fatalf("merge: %v", err)
	}
	want := []plan.Request{{
		Strategy:     plan.StrategySquash,
		ParentPath:   "/r",
		ParentBranch: "main",
		ChildPath:    "/w/a",
		ChildBranch:  "feat/a",
		Subject:      "Squash merge feat/a",
	}}
	if !reflect.DeepEqual(w.Merges, want) {
		t.Fatalf("merges = %+v, want %+v", w.Merges, want)
	}
}

func TestMergeReleasesBothFoldersWhenItFails(t *testing.T) {
	w := rootfix.NewWorld()
	w.Faults["merge"] = rootfix.ErrBoom
	_, err := w.Service().Merge(combine.MergeRequest{Space: rootfix.Space, Key: rootfix.AKey})
	if !errors.Is(err, rootfix.ErrBoom) {
		t.Fatalf("err = %v, want boom", err)
	}
	if !w.Operation.Failed {
		t.Fatalf("operation = %+v, want failed", w.Operation)
	}
	want := []string{"wt:a=busy:Merging", "repo:/r=busy:Merging", "wt:a=ready:", "repo:/r=ready:"}
	if !slices.Equal(w.States, want) {
		t.Fatalf("states = %v, want %v", w.States, want)
	}
}
