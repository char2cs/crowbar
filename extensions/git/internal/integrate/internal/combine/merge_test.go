package combine_test

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/combine"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/kind"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	domainmerge "github.com/char2cs/crowbar/extensions/git/internal/merge"
)

type mergeRefusal struct {
	name    string
	key     string
	Chosen  lock.Strategy
	setup   func(*fake.World)
	refusal string
	Busy    bool
	failure error
}

func (tc mergeRefusal) run(t *testing.T) {
	w := fake.NewWorld()
	if tc.setup != nil {
		tc.setup(w)
	}
	_, err := w.Service().Merge(combine.MergeRequest{Space: fake.Space, Key: tc.key, Strategy: tc.Chosen})
	if !tc.matches(err) {
		t.Fatalf("err = %v, want refusal %q busy %v failure %v", err, tc.refusal, tc.Busy, tc.failure)
	}
	if w.DidWork() {
		t.Fatalf("a refused merge did work: ops=%d states=%v", w.Started(), w.States())
	}
}

func (tc mergeRefusal) matches(err error) bool {
	if tc.Busy {
		return fake.IsBusy(err)
	}
	if tc.failure != nil {
		return errors.Is(err, tc.failure)
	}
	return fake.RefusedWith(err, tc.refusal)
}

func TestMergeRefuses(t *testing.T) {
	cases := []mergeRefusal{
		{name: "a locked parent", key: fake.UnderLock, refusal: "parent is locked"},
		{name: "a placeholder parent", key: fake.UnderHold, refusal: "parent branch is not yet provisioned"},
		{name: "a row with no parent", key: fake.RepoKey, refusal: "This row has no branch of its own."},
		{name: "an unknown row", key: "wt:none", refusal: "This row has no branch of its own."},
		{name: "a worktree with no parent", key: fake.LostKey, refusal: "This branch has no parent to merge into."},
		{
			name:    "a rebase of a branch that has children",
			key:     fake.AKey,
			Chosen:  lock.StrategyRebase,
			refusal: "rebase forbidden for non-leaf child",
		},
		{
			name: "a busy child",
			key:  fake.AKey,
			Busy: true,
			setup: func(w *fake.World) {
				w.Edit(fake.AKey, func(f *kind.Folder) { f.Busy = true })
			},
		},
		{
			name: "a busy parent",
			key:  fake.AKey,
			Busy: true,
			setup: func(w *fake.World) {
				w.Edit(fake.RepoKey, func(f *kind.Folder) { f.Busy = true })
			},
		},
		{name: "a stored strategy that cannot be read", key: fake.AKey, failure: fake.ErrBoom, setup: fake.Fault("strategy")},
		{name: "folders that cannot be listed", key: fake.AKey, failure: fake.ErrBoom, setup: fake.Fault("list")},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type mergeCase struct {
	name    string
	key     string
	parent  string
	Chosen  lock.Strategy
	Stored  lock.Strategy
	Outcome domainmerge.Outcome
	want    domainmerge.Strategy
	Note    string
}

func (tc mergeCase) run(t *testing.T) {
	w := fake.NewWorld()
	w.SetOutcome(tc.Outcome)
	if tc.Stored != "" {
		w.SetChosen(tc.Stored)
	}
	result, err := w.Service().Merge(combine.MergeRequest{Space: fake.Space, Key: tc.key, Strategy: tc.Chosen})
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	want := combine.MergeResult{ConflictsPending: tc.Outcome.ConflictsPending, ParentTip: tc.Outcome.ParentTip}
	if result != want {
		t.Fatalf("result = %+v, want %+v", result, want)
	}
	if w.Operation().Kind() != "git.merge" || w.Operation().Folder() != tc.key {
		t.Fatalf("operation = %+v", w.Operation())
	}
	if want := fake.Saved(tc.key, tc.parent); w.Operation().State() != want {
		t.Fatalf("saved state = %s, want %s", w.Operation().State(), want)
	}
	fake.RequireFinished(t, w, tc.Note)
	wantStates := []string{tc.key + "=busy:Merging", tc.parent + "=busy:Merging", tc.key + "=ready:", tc.parent + "=ready:"}
	if !slices.Equal(w.States(), wantStates) {
		t.Fatalf("states = %v, want %v", w.States(), wantStates)
	}
	if len(w.Merges()) != 1 || w.Merges()[0].Strategy != tc.want {
		t.Fatalf("merges = %+v, want strategy %s", w.Merges(), tc.want)
	}
}

func TestMerge(t *testing.T) {
	cases := []mergeCase{
		{
			name:    "uses the stored strategy",
			key:     fake.AKey,
			parent:  fake.RepoKey,
			Stored:  lock.StrategyMerge,
			Outcome: domainmerge.Outcome{ParentTip: "tip"},
			want:    domainmerge.StrategyMerge,
		},
		{
			name:    "an explicit strategy wins",
			key:     fake.CKey,
			parent:  fake.RepoKey,
			Chosen:  lock.StrategyRebase,
			Outcome: domainmerge.Outcome{ParentTip: "tip"},
			want:    domainmerge.StrategyRebase,
		},
		{
			name:    "resolves the parent through a user folder",
			key:     fake.UnderUser,
			parent:  fake.AKey,
			Outcome: domainmerge.Outcome{ParentTip: "tip"},
			want:    domainmerge.StrategySquash,
		},
		{
			name:    "a conflict finishes as conflicts pending",
			key:     fake.AKey,
			parent:  fake.RepoKey,
			Outcome: domainmerge.Outcome{ConflictsPending: true},
			want:    domainmerge.StrategySquash,
			Note:    "conflicts pending",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestMergeRequestsTheChildAndParentPaths(t *testing.T) {
	w := fake.NewWorld()
	if _, err := w.Service().Merge(combine.MergeRequest{Space: fake.Space, Key: fake.AKey}); err != nil {
		t.Fatalf("merge: %v", err)
	}
	want := []domainmerge.Request{{
		Strategy:     domainmerge.StrategySquash,
		ParentPath:   "/r",
		ParentBranch: "main",
		ChildPath:    "/w/a",
		ChildBranch:  "feat/a",
		Subject:      "Squash merge feat/a",
	}}
	if !reflect.DeepEqual(w.Merges(), want) {
		t.Fatalf("merges = %+v, want %+v", w.Merges(), want)
	}
}

func TestMergeReleasesBothFoldersWhenItFails(t *testing.T) {
	w := fake.NewWorld()
	w.Fail("merge", fake.ErrBoom)
	_, err := w.Service().Merge(combine.MergeRequest{Space: fake.Space, Key: fake.AKey})
	if !errors.Is(err, fake.ErrBoom) {
		t.Fatalf("err = %v, want boom", err)
	}
	if !w.Operation().Failed() {
		t.Fatalf("operation = %+v, want failed", w.Operation())
	}
	want := []string{"wt:a=busy:Merging", "repo:/r=busy:Merging", "wt:a=ready:", "repo:/r=ready:"}
	if !slices.Equal(w.States(), want) {
		t.Fatalf("states = %v, want %v", w.States(), want)
	}
}
