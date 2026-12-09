package integrate_test

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	"github.com/char2cs/crowbar/extensions/git/internal/merge"
)

type mergeRefusal struct {
	name     string
	key      string
	strategy lock.Strategy
	setup    func(*world)
	refusal  string
	busy     bool
	failure  error
}

func (tc mergeRefusal) run(t *testing.T) {
	w := newWorld()
	if tc.setup != nil {
		tc.setup(w)
	}
	_, err := w.service().Merge(integrate.MergeRequest{Space: space, Key: tc.key, Strategy: tc.strategy})
	if !tc.matches(err) {
		t.Fatalf("err = %v, want refusal %q busy %v failure %v", err, tc.refusal, tc.busy, tc.failure)
	}
	if w.didWork() {
		t.Fatalf("a refused merge did work: ops=%d states=%v", w.started, w.states)
	}
}

func (tc mergeRefusal) matches(err error) bool {
	if tc.busy {
		return isBusy(err)
	}
	if tc.failure != nil {
		return errors.Is(err, tc.failure)
	}
	return refusedWith(err, tc.refusal)
}

func TestMergeRefuses(t *testing.T) {
	cases := []mergeRefusal{
		{name: "a locked parent", key: underLock, refusal: "parent is locked"},
		{name: "a placeholder parent", key: underHold, refusal: "parent branch is not yet provisioned"},
		{name: "a row with no parent", key: repoKey, refusal: "This row has no branch of its own."},
		{name: "an unknown row", key: "wt:none", refusal: "This row has no branch of its own."},
		{name: "a worktree with no parent", key: lostKey, refusal: "This branch has no parent to merge into."},
		{
			name:     "a rebase of a branch that has children",
			key:      aKey,
			strategy: lock.StrategyRebase,
			refusal:  "rebase forbidden for non-leaf child",
		},
		{
			name: "a busy child",
			key:  aKey,
			busy: true,
			setup: func(w *world) {
				w.edit(aKey, func(f *integrate.Folder) { f.Busy = true })
			},
		},
		{
			name: "a busy parent",
			key:  aKey,
			busy: true,
			setup: func(w *world) {
				w.edit(repoKey, func(f *integrate.Folder) { f.Busy = true })
			},
		},
		{name: "a stored strategy that cannot be read", key: aKey, failure: errBoom, setup: fault("strategy")},
		{name: "folders that cannot be listed", key: aKey, failure: errBoom, setup: fault("list")},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type mergeCase struct {
	name     string
	key      string
	parent   string
	strategy lock.Strategy
	stored   lock.Strategy
	outcome  merge.Outcome
	want     merge.Strategy
	note     string
}

func (tc mergeCase) run(t *testing.T) {
	w := newWorld()
	w.outcome = tc.outcome
	if tc.stored != "" {
		w.strategy = tc.stored
	}
	result, err := w.service().Merge(integrate.MergeRequest{Space: space, Key: tc.key, Strategy: tc.strategy})
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	want := integrate.MergeResult{ConflictsPending: tc.outcome.ConflictsPending, ParentTip: tc.outcome.ParentTip}
	if result != want {
		t.Fatalf("result = %+v, want %+v", result, want)
	}
	if w.operation.kind != "git.merge" || w.operation.folder != tc.key {
		t.Fatalf("operation = %+v", w.operation)
	}
	if want := saved(tc.key, tc.parent); w.operation.state != want {
		t.Fatalf("saved state = %s, want %s", w.operation.state, want)
	}
	requireFinished(t, w, tc.note)
	wantStates := []string{tc.key + "=busy:Merging", tc.parent + "=busy:Merging", tc.key + "=ready:", tc.parent + "=ready:"}
	if !slices.Equal(w.states, wantStates) {
		t.Fatalf("states = %v, want %v", w.states, wantStates)
	}
	if len(w.merges) != 1 || w.merges[0].Strategy != tc.want {
		t.Fatalf("merges = %+v, want strategy %s", w.merges, tc.want)
	}
}

func requireFinished(
	t *testing.T,
	w *world,
	note string,
) {
	if w.operation.failed {
		t.Fatalf("operation failed: %+v", w.operation)
	}
	if !w.operation.succeeded {
		t.Fatalf("operation did not succeed: %+v", w.operation)
	}
	if w.operation.note != note {
		t.Fatalf("note = %q, want %q", w.operation.note, note)
	}
}

func TestMerge(t *testing.T) {
	cases := []mergeCase{
		{
			name:    "uses the stored strategy",
			key:     aKey,
			parent:  repoKey,
			stored:  lock.StrategyMerge,
			outcome: merge.Outcome{ParentTip: "tip"},
			want:    merge.StrategyMerge,
		},
		{
			name:     "an explicit strategy wins",
			key:      cKey,
			parent:   repoKey,
			strategy: lock.StrategyRebase,
			outcome:  merge.Outcome{ParentTip: "tip"},
			want:     merge.StrategyRebase,
		},
		{
			name:    "resolves the parent through a user folder",
			key:     underUser,
			parent:  aKey,
			outcome: merge.Outcome{ParentTip: "tip"},
			want:    merge.StrategySquash,
		},
		{
			name:    "a conflict finishes as conflicts pending",
			key:     aKey,
			parent:  repoKey,
			outcome: merge.Outcome{ConflictsPending: true},
			want:    merge.StrategySquash,
			note:    "conflicts pending",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestMergeRequestsTheChildAndParentPaths(t *testing.T) {
	w := newWorld()
	if _, err := w.service().Merge(integrate.MergeRequest{Space: space, Key: aKey}); err != nil {
		t.Fatalf("merge: %v", err)
	}
	want := []merge.Request{{
		Strategy:     merge.StrategySquash,
		ParentPath:   "/r",
		ParentBranch: "main",
		ChildPath:    "/w/a",
		ChildBranch:  "feat/a",
		Subject:      "Squash merge feat/a",
	}}
	if !reflect.DeepEqual(w.merges, want) {
		t.Fatalf("merges = %+v, want %+v", w.merges, want)
	}
}

func TestMergeReleasesBothFoldersWhenItFails(t *testing.T) {
	w := newWorld()
	w.faults["merge"] = errBoom
	_, err := w.service().Merge(integrate.MergeRequest{Space: space, Key: aKey})
	if !errors.Is(err, errBoom) {
		t.Fatalf("err = %v, want boom", err)
	}
	if !w.operation.failed {
		t.Fatalf("operation = %+v, want failed", w.operation)
	}
	want := []string{"wt:a=busy:Merging", "repo:/r=busy:Merging", "wt:a=ready:", "repo:/r=ready:"}
	if !slices.Equal(w.states, want) {
		t.Fatalf("states = %v, want %v", w.states, want)
	}
}
