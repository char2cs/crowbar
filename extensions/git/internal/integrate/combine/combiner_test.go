package combine_test

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/combine"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/kind"
	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	plan "github.com/char2cs/crowbar/extensions/git/internal/merge/plan"
)

type mergeRefusal struct {
	name    string
	key     string
	Chosen  scope.Strategy
	setup   func(*World)
	refusal string
	Busy    bool
	failure error
}

func (tc mergeRefusal) run(t *testing.T) {
	w := NewWorld()
	if tc.setup != nil {
		tc.setup(w)
	}
	_, err := w.Service().Merge(combine.MergeRequest{Space: Space, Key: tc.key, Strategy: tc.Chosen})
	if !tc.matches(err) {
		t.Fatalf("err = %v, want refusal %q busy %v failure %v", err, tc.refusal, tc.Busy, tc.failure)
	}
	if w.DidWork() {
		t.Fatalf("a refused merge did work: ops=%d states=%v", w.Started(), w.States())
	}
}

func (tc mergeRefusal) matches(err error) bool {
	if tc.Busy {
		return IsBusy(err)
	}
	if tc.failure != nil {
		return errors.Is(err, tc.failure)
	}
	return RefusedWith(err, tc.refusal)
}

func TestMergeRefuses(t *testing.T) {
	cases := []mergeRefusal{
		{name: "a locked parent", key: UnderLock, refusal: "parent is locked"},
		{name: "a placeholder parent", key: UnderHold, refusal: "parent branch is not yet provisioned"},
		{name: "a row with no parent", key: RepoKey, refusal: "This row has no branch of its own."},
		{name: "an unknown row", key: "wt:none", refusal: "This row has no branch of its own."},
		{name: "a worktree with no parent", key: LostKey, refusal: "This branch has no parent to merge into."},
		{
			name:    "a rebase of a branch that has children",
			key:     AKey,
			Chosen:  scope.StrategyRebase,
			refusal: "rebase forbidden for non-leaf child",
		},
		{
			name: "a busy child",
			key:  AKey,
			Busy: true,
			setup: func(w *World) {
				w.Edit(AKey, func(f *kind.Folder) { f.Busy = true })
			},
		},
		{
			name: "a busy parent",
			key:  AKey,
			Busy: true,
			setup: func(w *World) {
				w.Edit(RepoKey, func(f *kind.Folder) { f.Busy = true })
			},
		},
		{name: "a stored strategy that cannot be read", key: AKey, failure: ErrBoom, setup: Fault("strategy")},
		{name: "folders that cannot be listed", key: AKey, failure: ErrBoom, setup: Fault("list")},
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
	w := NewWorld()
	w.SetOutcome(tc.Outcome)
	if tc.Stored != "" {
		w.SetChosen(tc.Stored)
	}
	result, err := w.Service().Merge(combine.MergeRequest{Space: Space, Key: tc.key, Strategy: tc.Chosen})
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
	if want := Saved(tc.key, tc.parent); w.Operation().State() != want {
		t.Fatalf("saved state = %s, want %s", w.Operation().State(), want)
	}
	RequireFinished(t, w, tc.Note)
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
			key:     AKey,
			parent:  RepoKey,
			Stored:  scope.StrategyMerge,
			Outcome: plan.Outcome{ParentTip: "tip"},
			want:    plan.StrategyMerge,
		},
		{
			name:    "an explicit strategy wins",
			key:     CKey,
			parent:  RepoKey,
			Chosen:  scope.StrategyRebase,
			Outcome: plan.Outcome{ParentTip: "tip"},
			want:    plan.StrategyRebase,
		},
		{
			name:    "resolves the parent through a user folder",
			key:     UnderUser,
			parent:  AKey,
			Outcome: plan.Outcome{ParentTip: "tip"},
			want:    plan.StrategySquash,
		},
		{
			name:    "a conflict finishes as conflicts pending",
			key:     AKey,
			parent:  RepoKey,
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
	w := NewWorld()
	if _, err := w.Service().Merge(combine.MergeRequest{Space: Space, Key: AKey}); err != nil {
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
	if !reflect.DeepEqual(w.Merges(), want) {
		t.Fatalf("merges = %+v, want %+v", w.Merges(), want)
	}
}

func TestMergeReleasesBothFoldersWhenItFails(t *testing.T) {
	w := NewWorld()
	w.Fail("merge", ErrBoom)
	_, err := w.Service().Merge(combine.MergeRequest{Space: Space, Key: AKey})
	if !errors.Is(err, ErrBoom) {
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

type mergeActionCase struct {
	name     string
	call     invocation.Call
	values   string
	conflict bool
	reply    string
	Kind     problem.ErrorKind
	Chosen   plan.Strategy
}

func (tc mergeActionCase) run(t *testing.T) {
	w := NewWorld()
	w.SetOutcome(plan.Outcome{ConflictsPending: tc.conflict})
	result, err := Invoke(t, w, "git.merge", tc.call, tc.values)
	if tc.Kind != "" {
		RequireKind(t, err, tc.Kind)
		return
	}
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if result.Value != tc.reply {
		t.Fatalf("reply = %q, want %q", result.Value, tc.reply)
	}
	if len(w.Merges()) != 1 || w.Merges()[0].Strategy != tc.Chosen {
		t.Fatalf("merges = %+v, want one with strategy %q", w.Merges(), tc.Chosen)
	}
}

func TestMergeAction(t *testing.T) {
	cases := []mergeActionCase{
		{
			name:   "the stored strategy when the page sends none",
			call:   invocation.Call{FolderKey: CKey},
			values: `{"workspace":"f1"}`,
			reply:  `{"conflictsPending":false}`,
			Chosen: plan.StrategySquash,
		},
		{
			name:     "a chosen strategy and its conflicts",
			call:     invocation.Call{FolderKey: CKey, OwnedFolder: CKey},
			values:   `{"workspace":"f1","strategy":"rebase"}`,
			conflict: true,
			reply:    `{"conflictsPending":true}`,
			Chosen:   plan.StrategyRebase,
		},
		{name: "a row with no parent", call: invocation.Call{FolderKey: RepoKey}, values: `{"workspace":"f1"}`, Kind: problem.KindRefused},
		{name: "malformed values", call: invocation.Call{FolderKey: CKey}, values: `{`, Kind: problem.KindInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
