package combine_test

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/combine"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/kind"
	"github.com/char2cs/crowbar/extensions/git/tests/integration"

	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"

	plan "github.com/char2cs/crowbar/extensions/git/internal/merge/plan"
)

type mergeRefusal struct {
	name    string
	key     string
	Chosen  scope.Strategy
	setup   func(*integration.World)
	refusal string
	Busy    bool
	failure error
}

func (tc mergeRefusal) run(t *testing.T) {
	w := integration.NewWorld()
	if tc.setup != nil {
		tc.setup(w)
	}
	_, err := w.Service().Merge(combine.MergeRequest{Space: integration.Space, Key: tc.key, Strategy: tc.Chosen})
	if !tc.matches(err) {
		t.Fatalf("err = %v, want refusal %q busy %v failure %v", err, tc.refusal, tc.Busy, tc.failure)
	}
	if w.DidWork() {
		t.Fatalf("a refused merge did work: ops=%d states=%v", w.Started(), w.States())
	}
}

func (tc mergeRefusal) matches(err error) bool {
	if tc.Busy {
		return integration.IsBusy(err)
	}
	if tc.failure != nil {
		return errors.Is(err, tc.failure)
	}
	return integration.RefusedWith(err, tc.refusal)
}

func detach(key string) func(*integration.World) {
	return func(w *integration.World) {
		w.Edit(key, func(folder *kind.Folder) { folder.Branch = "" })
	}
}

func TestMergeRefuses(t *testing.T) {
	cases := []mergeRefusal{
		{name: "a locked parent", key: integration.UnderLock, refusal: "parent is locked"},
		{name: "a placeholder parent", key: integration.UnderHold, refusal: "parent branch is not yet provisioned"},
		{
			name:    "a detached parent",
			key:     integration.AKey,
			setup:   detach(integration.RepoKey),
			refusal: "The parent is not on a branch. Check one out there, then merge again.",
		},
		{name: "a row with no parent", key: integration.RepoKey, refusal: "This row has no branch of its own."},
		{name: "an unknown row", key: "wt:none", refusal: "This row has no branch of its own."},
		{name: "a worktree with no parent", key: integration.LostKey, refusal: "This branch has no parent to merge into."},
		{
			name:    "a rebase of a branch that has children",
			key:     integration.AKey,
			Chosen:  scope.StrategyRebase,
			refusal: "rebase forbidden for non-leaf child",
		},
		{
			name: "a busy child",
			key:  integration.AKey,
			Busy: true,
			setup: func(w *integration.World) {
				w.Edit(integration.AKey, func(f *kind.Folder) { f.Busy = true })
			},
		},
		{
			name: "a busy parent",
			key:  integration.AKey,
			Busy: true,
			setup: func(w *integration.World) {
				w.Edit(integration.RepoKey, func(f *kind.Folder) { f.Busy = true })
			},
		},
		{name: "a stored strategy that cannot be read", key: integration.AKey, failure: integration.ErrBoom, setup: integration.Fault("strategy")},
		{name: "folders that cannot be listed", key: integration.AKey, failure: integration.ErrBoom, setup: integration.Fault("list")},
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
	Refusal string
}

func (tc mergeCase) run(t *testing.T) {
	w := integration.NewWorld()
	w.SetOutcome(tc.Outcome)
	if tc.Stored != "" {
		w.SetChosen(tc.Stored)
	}
	result, err := w.Service().Merge(combine.MergeRequest{Space: integration.Space, Key: tc.key, Strategy: tc.Chosen})
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	want := combine.MergeResult{ConflictsPending: tc.Outcome.ConflictsPending, ParentTip: tc.Outcome.ParentTip, Refusal: tc.Refusal}
	if result != want {
		t.Fatalf("result = %+v, want %+v", result, want)
	}
	if w.Operation().Kind() != "git.merge" || w.Operation().Folder() != tc.key {
		t.Fatalf("operation = %+v", w.Operation())
	}
	if want := integration.Saved(tc.key, tc.parent); w.Operation().State() != want {
		t.Fatalf("saved state = %s, want %s", w.Operation().State(), want)
	}
	integration.RequireFinished(t, w, tc.Note)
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
			key:     integration.AKey,
			parent:  integration.RepoKey,
			Stored:  scope.StrategyMerge,
			Outcome: plan.Outcome{ParentTip: "tip"},
			want:    plan.StrategyMerge,
		},
		{
			name:    "an explicit strategy wins",
			key:     integration.CKey,
			parent:  integration.RepoKey,
			Chosen:  scope.StrategyRebase,
			Outcome: plan.Outcome{ParentTip: "tip"},
			want:    plan.StrategyRebase,
		},
		{
			name:    "resolves the parent through a user folder",
			key:     integration.UnderUser,
			parent:  integration.AKey,
			Outcome: plan.Outcome{ParentTip: "tip"},
			want:    plan.StrategySquash,
		},
		{
			name:    "a conflict finishes as conflicts pending",
			key:     integration.AKey,
			parent:  integration.RepoKey,
			Outcome: plan.Outcome{ConflictsPending: true},
			want:    plan.StrategySquash,
			Note:    "conflicts pending",
			Refusal: "feat/a could not be merged into main: conflicts in 0 files. Nothing was changed.",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestMergeRequestsTheChildAndParentPaths(t *testing.T) {
	w := integration.NewWorld()
	if _, err := w.Service().Merge(combine.MergeRequest{Space: integration.Space, Key: integration.AKey}); err != nil {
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

type markCase struct {
	name     string
	chosen   scope.Strategy
	conflict bool
	empty    bool
	failure  error
	want     []string
}

func (tc markCase) run(t *testing.T) {
	w := integration.NewWorld()
	tip := "landed"
	if tc.empty {
		tip = ""
	}
	w.SetOutcome(plan.Outcome{ConflictsPending: tc.conflict, ParentTip: tip})
	if tc.failure != nil {
		w.Fail("update-ref", tc.failure)
	}
	req := combine.MergeRequest{Space: integration.Space, Key: integration.AKey, Strategy: tc.chosen}
	if tc.chosen == scope.StrategyRebase {
		req.Key = integration.CKey
	}
	_, err := w.Service().Merge(req)
	if !errors.Is(err, tc.failure) {
		t.Fatalf("err = %v, want %v", err, tc.failure)
	}
	if !slices.Equal(w.Marks(), tc.want) {
		t.Fatalf("marks = %v, want %v", w.Marks(), tc.want)
	}
}

func TestASquashMovesTheForkPoint(t *testing.T) {
	ref := "/w/a refs/worktree/crowbar/merged/main/"
	both := []string{ref + "landed landed", ref + "tip before-merge"}
	cases := []markCase{
		{name: "to the tip that was merged, not one committed meanwhile", chosen: scope.StrategySquash, want: both},
		{name: "not after a merge commit", chosen: scope.StrategyMerge},
		{name: "not when the squash committed nothing", chosen: scope.StrategySquash, empty: true},
		{name: "not after a rebase", chosen: scope.StrategyRebase},
		{name: "not while conflicts are pending", chosen: scope.StrategySquash, conflict: true},
		{name: "reporting a refused write", chosen: scope.StrategySquash, failure: integration.ErrBoom, want: both[:1]},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestMergeReleasesBothFoldersWhenItFails(t *testing.T) {
	w := integration.NewWorld()
	w.Fail("merge", integration.ErrBoom)
	_, err := w.Service().Merge(combine.MergeRequest{Space: integration.Space, Key: integration.AKey})
	if !errors.Is(err, integration.ErrBoom) {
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
	standing bool
	stuck    bool
	refusal  string
	reply    string
	Kind     problem.ErrorKind
	Chosen   plan.Strategy
}

func (tc mergeActionCase) run(t *testing.T) {
	w := integration.NewWorld()
	w.SetOutcome(plan.Outcome{ConflictsPending: tc.conflict, ConflictFiles: 2, Stuck: tc.stuck})
	if tc.standing {
		w.Clash("/w/c", "main")
	}
	result, err := integration.Invoke(t, w, "git.merge", tc.call, tc.values)
	if tc.Kind != "" {
		integration.RequireKind(t, err, tc.Kind)
		if !strings.HasSuffix(err.Error(), tc.refusal) {
			t.Fatalf("err = %q, want %q", err, tc.refusal)
		}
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
			call:   invocation.Call{FolderKey: integration.CKey},
			values: `{"workspace":"f1"}`,
			reply:  `{"conflictsPending":false}`,
			Chosen: plan.StrategySquash,
		},
		{
			name:     "a chosen strategy and its conflicts",
			call:     invocation.Call{FolderKey: integration.CKey, OwnedFolder: integration.CKey},
			values:   `{"workspace":"f1","strategy":"rebase"}`,
			conflict: true,
			standing: true,
			reply:    `{"conflictsPending":true}`,
			Chosen:   plan.StrategyRebase,
		},
		{
			name:     "a rebase conflict the two tips do not show",
			call:     invocation.Call{FolderKey: integration.CKey, OwnedFolder: integration.CKey},
			values:   `{"workspace":"f1","strategy":"rebase"}`,
			conflict: true,
			Kind:     problem.KindRefused,
			refusal:  "feat/c could not be rebased onto main: conflicts in 2 files. Nothing was changed.",
		},
		{
			name:     "a conflict that could not be undone",
			call:     invocation.Call{FolderKey: integration.CKey, OwnedFolder: integration.CKey},
			values:   `{"workspace":"f1","strategy":"rebase"}`,
			conflict: true,
			standing: true,
			stuck:    true,
			Kind:     problem.KindRefused,
			refusal:  "feat/c could not be rebased onto main: conflicts in 2 files. Undoing it failed, so feat/c is left with the conflicts.",
		},
		{name: "a row with no parent", call: invocation.Call{FolderKey: integration.RepoKey}, values: `{"workspace":"f1"}`, Kind: problem.KindRefused},
		{name: "malformed values", call: invocation.Call{FolderKey: integration.CKey}, values: `{`, Kind: problem.KindInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
