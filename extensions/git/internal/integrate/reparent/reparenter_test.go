package reparent_test

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/kind"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/reparent"
	"github.com/char2cs/crowbar/extensions/git/tests/integration"

	move "github.com/char2cs/crowbar/extensions/git/internal/merge/move"

	plan "github.com/char2cs/crowbar/extensions/git/internal/merge/plan"
)

type reparentRefusal struct {
	name    string
	key     string
	to      string
	setup   func(*integration.World)
	refusal string
	Busy    bool
	failure error
}

func (tc reparentRefusal) run(t *testing.T) {
	w := integration.NewWorld()
	w.Script("/w/a", "tip-a", "rev-parse", "HEAD")
	if tc.setup != nil {
		tc.setup(w)
	}
	_, err := w.Service().Reparent(reparent.Request{Space: integration.Space, Key: tc.key, ToOwnedKey: tc.to})
	if !tc.matches(err) {
		t.Fatalf("err = %v, want refusal %q busy %v failure %v", err, tc.refusal, tc.Busy, tc.failure)
	}
	if w.DidWork() {
		t.Fatalf("a refused move did work: ops=%d moves=%v reparents=%v", w.Started(), w.Moves(), w.Reparents())
	}
}

func (tc reparentRefusal) matches(err error) bool {
	if tc.Busy {
		return integration.IsBusy(err)
	}
	if tc.failure != nil {
		return errors.Is(err, tc.failure)
	}
	return integration.RefusedWith(err, tc.refusal)
}

func TestReparentRefuses(t *testing.T) {
	cases := []reparentRefusal{
		{name: "a placeholder target", key: integration.CKey, to: integration.HolderKey, refusal: "That branch hasn't been checked out yet — try again once it has"},
		{name: "another repository", key: integration.CKey, to: integration.OtherKey, refusal: "A row stays in the project home or the repo it belongs to"},
		{name: "a target outside any owned folder", key: integration.CKey, to: "", refusal: "A row stays in the project home or the repo it belongs to"},
		{name: "itself", key: integration.CKey, to: integration.CKey, refusal: "cannot reparent a workspace onto itself"},
		{name: "a branch that has children", key: integration.AKey, to: integration.CKey, refusal: "child has children"},
		{
			name:    "a locked branch",
			key:     integration.CKey,
			to:      integration.AKey,
			refusal: "workspace is locked",
			setup: func(w *integration.World) {
				w.Edit(integration.CKey, func(f *kind.Folder) { f.Locked = true })
			},
		},
		{name: "a row that is not a worktree", key: integration.RepoKey, to: integration.AKey, refusal: "This row cannot be moved."},
		{
			name: "a busy branch",
			key:  integration.CKey,
			to:   integration.AKey,
			Busy: true,
			setup: func(w *integration.World) {
				w.Edit(integration.CKey, func(f *kind.Folder) { f.Busy = true })
			},
		},
		{
			name:    "a branch with a working thread",
			key:     integration.CKey,
			to:      integration.AKey,
			refusal: "workspace has a working chat",
			setup: func(w *integration.World) {
				w.MarkRunning(integration.CKey)
			},
		},
		{
			name:    "threads that cannot be read",
			key:     integration.CKey,
			to:      integration.AKey,
			failure: integration.ErrBoom,
			setup: func(w *integration.World) {
				w.Fail("running", integration.ErrBoom)
			},
		},
		{
			name:    "folders that cannot be listed",
			key:     integration.CKey,
			to:      integration.AKey,
			failure: integration.ErrBoom,
			setup: func(w *integration.World) {
				w.Fail("list", integration.ErrBoom)
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type reparentCase struct {
	name    string
	key     string
	to      string
	setup   func(*integration.World)
	Outcome plan.Outcome
	moved   bool
	base    string
	Note    string
}

func (tc reparentCase) run(t *testing.T) {
	w := integration.NewWorld()
	w.SetOutcome(tc.Outcome)
	w.Script("/w/a", "tip-a", "rev-parse", "HEAD")
	w.Script("/w/c", "base-old", "merge-base", "main", "feat/c")
	w.Script("/w/c", "base-tip", "merge-base", "tip-a", "feat/c")
	if tc.setup != nil {
		tc.setup(w)
	}
	result, err := w.Service().Reparent(reparent.Request{Space: integration.Space, Key: tc.key, ToOwnedKey: tc.to})
	if err != nil {
		t.Fatalf("reparent: %v", err)
	}
	want := reparent.Result{Moved: tc.moved, ConflictsPending: tc.Outcome.ConflictsPending}
	if result != want {
		t.Fatalf("result = %+v, want %+v", result, want)
	}
	if !tc.moved {
		requireIdle(t, w)
		return
	}
	requireReplayed(t, w, tc)
}

func requireIdle(
	t *testing.T,
	w *integration.World,
) {
	t.Helper()
	if w.DidWork() {
		t.Fatalf("a no-op move did work: ops=%d moves=%v reparents=%v", w.Started(), w.Moves(), w.Reparents())
	}
}

func requireReplayed(
	t *testing.T,
	w *integration.World,
	tc reparentCase,
) {
	t.Helper()
	if w.Operation().Kind() != "git.reparent" || w.Operation().Folder() != tc.key {
		t.Fatalf("operation = %+v", w.Operation())
	}
	if want := integration.Saved(tc.key); w.Operation().State() != want {
		t.Fatalf("saved state = %s, want %s", w.Operation().State(), want)
	}
	integration.RequireFinished(t, w, tc.Note)
	if want := []string{tc.key + ">" + tc.to}; !slices.Equal(w.Moves(), want) {
		t.Fatalf("moves = %v, want %v", w.Moves(), want)
	}
	wantStates := []string{tc.key + "=busy:Moving", tc.key + "=ready:"}
	if !slices.Equal(w.States(), wantStates) {
		t.Fatalf("states = %v, want %v", w.States(), wantStates)
	}
	want := []move.ReparentRequest{{Dir: "/w/c", NewTip: "tip-a", Base: tc.base, Branch: "feat/c"}}
	if !reflect.DeepEqual(w.Reparents(), want) {
		t.Fatalf("reparents = %+v, want %+v", w.Reparents(), want)
	}
}

func TestReparent(t *testing.T) {
	cases := []reparentCase{
		{name: "replays onto the new parent from the old parent's fork", key: integration.CKey, to: integration.AKey, moved: true, base: "base-old"},
		{
			name:  "falls back to the new tip when the old parent shares no base",
			key:   integration.CKey,
			to:    integration.AKey,
			moved: true,
			base:  "base-tip",
			setup: func(w *integration.World) {
				w.Unscript("/w/c", "merge-base", "main", "feat/c")
			},
		},
		{
			name:    "a conflict leaves the move standing and finishes as conflicts pending",
			key:     integration.CKey,
			to:      integration.AKey,
			moved:   true,
			base:    "base-old",
			Outcome: plan.Outcome{ConflictsPending: true},
			Note:    "conflicts pending",
		},
		{name: "dropping onto the current parent changes nothing", key: integration.CKey, to: integration.RepoKey},
		{name: "dropping into a user folder of the same owned parent changes nothing", key: integration.UnderUser, to: integration.AKey},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type reparentFault struct {
	name  string
	fault string
}

func (tc reparentFault) run(t *testing.T) {
	w := integration.NewWorld()
	w.Script("/w/a", "tip-a", "rev-parse", "HEAD")
	w.Script("/w/c", "base-old", "merge-base", "main", "feat/c")
	w.Fail(tc.fault, integration.ErrBoom)
	if tc.fault == "tip" {
		w.Heal(tc.fault)
		w.Unscript("/w/a", "rev-parse", "HEAD")
	}
	if tc.fault == "base" {
		w.Heal(tc.fault)
		w.Unscript("/w/c", "merge-base", "main", "feat/c")
	}
	_, err := w.Service().Reparent(reparent.Request{Space: integration.Space, Key: integration.CKey, ToOwnedKey: integration.AKey})
	if err == nil {
		t.Fatalf("reparent: want a failure")
	}
	if !w.Operation().Failed() {
		t.Fatalf("operation = %+v, want failed", w.Operation())
	}
	if want := []string{"wt:c=busy:Moving", "wt:c=ready:"}; !slices.Equal(w.States(), want) {
		t.Fatalf("states = %v, want %v", w.States(), want)
	}
	if len(w.Moves()) != 0 {
		t.Fatalf("moves = %v, want none", w.Moves())
	}
}

func TestReparentReleasesTheFolderWhenItFails(t *testing.T) {
	cases := []reparentFault{
		{name: "the rebase fails", fault: "reparent"},
		{name: "the new parent's tip is unreadable", fault: "tip"},
		{name: "no merge base exists", fault: "base"},
		{name: "git cannot run", fault: "git"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestReparentFailsWhenThePlacementCannotBeStored(t *testing.T) {
	w := integration.NewWorld()
	w.Script("/w/a", "tip-a", "rev-parse", "HEAD")
	w.Script("/w/c", "base-old", "merge-base", "main", "feat/c")
	w.Fail("move", integration.ErrBoom)
	_, err := w.Service().Reparent(reparent.Request{Space: integration.Space, Key: integration.CKey, ToOwnedKey: integration.AKey})
	if !errors.Is(err, integration.ErrBoom) || !w.Operation().Failed() {
		t.Fatalf("err = %v, operation = %+v", err, w.Operation())
	}
}

type reparentActionCase struct {
	name   string
	values string
	Kind   problem.ErrorKind
	Moves  []string
}

func (tc reparentActionCase) run(t *testing.T) {
	w := integration.NewWorld()
	w.Script("/w/a", "tip-a", "rev-parse", "HEAD")
	w.Script("/w/c", "base-old", "merge-base", "main", "feat/c")
	result, err := integration.Invoke(t, w, "git.reparent", invocation.Call{FolderKey: integration.CKey}, tc.values)
	if tc.Kind != "" {
		integration.RequireKind(t, err, tc.Kind)
		return
	}
	if err != nil || result.Value != "" {
		t.Fatalf("result = %+v err = %v", result, err)
	}
	if !slices.Equal(w.Moves(), tc.Moves) {
		t.Fatalf("moves = %v, want %v", w.Moves(), tc.Moves)
	}
}

func TestReparentAction(t *testing.T) {
	cases := []reparentActionCase{
		{
			name:   "moves onto the owned target",
			values: `{"to-owned-key":"wt:a"}`,
			Moves:  []string{"wt:c>wt:a"},
		},
		{name: "a target outside any owned folder", values: `{}`, Kind: problem.KindRefused},
		{name: "malformed values", values: `{"to-owned-key":5}`, Kind: problem.KindInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
