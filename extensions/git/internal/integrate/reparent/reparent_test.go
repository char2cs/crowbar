package reparent_test

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/fixture/combinefix"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/kind"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/reparent"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/move"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/plan"
)

type reparentRefusal struct {
	name    string
	key     string
	to      string
	setup   func(*rootfix.World)
	refusal string
	Busy    bool
	failure error
}

func (tc reparentRefusal) run(t *testing.T) {
	w := rootfix.NewWorld()
	w.Script("/w/a", "tip-a", "rev-parse", "HEAD")
	if tc.setup != nil {
		tc.setup(w)
	}
	_, err := w.Service().Reparent(reparent.Request{Space: rootfix.Space, Key: tc.key, ToOwnedKey: tc.to})
	if !tc.matches(err) {
		t.Fatalf("err = %v, want refusal %q busy %v failure %v", err, tc.refusal, tc.Busy, tc.failure)
	}
	if w.DidWork() {
		t.Fatalf("a refused move did work: ops=%d moves=%v reparents=%v", w.Started, w.Moves, w.Reparents)
	}
}

func (tc reparentRefusal) matches(err error) bool {
	if tc.Busy {
		return rootfix.IsBusy(err)
	}
	if tc.failure != nil {
		return errors.Is(err, tc.failure)
	}
	return rootfix.RefusedWith(err, tc.refusal)
}

func TestReparentRefuses(t *testing.T) {
	cases := []reparentRefusal{
		{name: "a placeholder target", key: rootfix.CKey, to: rootfix.HolderKey, refusal: "That branch hasn't been checked out yet — try again once it has"},
		{name: "another repository", key: rootfix.CKey, to: rootfix.OtherKey, refusal: "A row stays in the project home or the repo it belongs to"},
		{name: "a target outside any owned folder", key: rootfix.CKey, to: "", refusal: "A row stays in the project home or the repo it belongs to"},
		{name: "itself", key: rootfix.CKey, to: rootfix.CKey, refusal: "cannot reparent a workspace onto itself"},
		{name: "a branch that has children", key: rootfix.AKey, to: rootfix.CKey, refusal: "child has children"},
		{
			name:    "a locked branch",
			key:     rootfix.CKey,
			to:      rootfix.AKey,
			refusal: "workspace is locked",
			setup: func(w *rootfix.World) {
				w.Edit(rootfix.CKey, func(f *kind.Folder) { f.Locked = true })
			},
		},
		{name: "a row that is not a worktree", key: rootfix.RepoKey, to: rootfix.AKey, refusal: "This row cannot be moved."},
		{
			name: "a busy branch",
			key:  rootfix.CKey,
			to:   rootfix.AKey,
			Busy: true,
			setup: func(w *rootfix.World) {
				w.Edit(rootfix.CKey, func(f *kind.Folder) { f.Busy = true })
			},
		},
		{
			name:    "a branch with a working thread",
			key:     rootfix.CKey,
			to:      rootfix.AKey,
			refusal: "workspace has a working chat",
			setup: func(w *rootfix.World) {
				w.Live[rootfix.CKey] = true
			},
		},
		{
			name:    "threads that cannot be read",
			key:     rootfix.CKey,
			to:      rootfix.AKey,
			failure: rootfix.ErrBoom,
			setup: func(w *rootfix.World) {
				w.Faults["running"] = rootfix.ErrBoom
			},
		},
		{
			name:    "folders that cannot be listed",
			key:     rootfix.CKey,
			to:      rootfix.AKey,
			failure: rootfix.ErrBoom,
			setup: func(w *rootfix.World) {
				w.Faults["list"] = rootfix.ErrBoom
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
	setup   func(*rootfix.World)
	Outcome plan.Outcome
	moved   bool
	base    string
	Note    string
}

func (tc reparentCase) run(t *testing.T) {
	w := rootfix.NewWorld()
	w.Outcome = tc.Outcome
	w.Script("/w/a", "tip-a", "rev-parse", "HEAD")
	w.Script("/w/c", "base-old", "merge-base", "main", "feat/c")
	w.Script("/w/c", "base-tip", "merge-base", "tip-a", "feat/c")
	if tc.setup != nil {
		tc.setup(w)
	}
	result, err := w.Service().Reparent(reparent.Request{Space: rootfix.Space, Key: tc.key, ToOwnedKey: tc.to})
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
	w *rootfix.World,
) {
	if w.DidWork() {
		t.Fatalf("a no-op move did work: ops=%d moves=%v reparents=%v", w.Started, w.Moves, w.Reparents)
	}
}

func requireReplayed(
	t *testing.T,
	w *rootfix.World,
	tc reparentCase,
) {
	if w.Operation.Kind != "git.reparent" || w.Operation.Folder != tc.key {
		t.Fatalf("operation = %+v", w.Operation)
	}
	if want := rootfix.Saved(tc.key); w.Operation.State != want {
		t.Fatalf("saved state = %s, want %s", w.Operation.State, want)
	}
	combinefix.RequireFinished(t, w, tc.Note)
	if want := []string{tc.key + ">" + tc.to}; !slices.Equal(w.Moves, want) {
		t.Fatalf("moves = %v, want %v", w.Moves, want)
	}
	wantStates := []string{tc.key + "=busy:Moving", tc.key + "=ready:"}
	if !slices.Equal(w.States, wantStates) {
		t.Fatalf("states = %v, want %v", w.States, wantStates)
	}
	want := []move.ReparentRequest{{Dir: "/w/c", NewTip: "tip-a", Base: tc.base, Branch: "feat/c"}}
	if !reflect.DeepEqual(w.Reparents, want) {
		t.Fatalf("reparents = %+v, want %+v", w.Reparents, want)
	}
}

func TestReparent(t *testing.T) {
	cases := []reparentCase{
		{name: "replays onto the new parent from the old parent's fork", key: rootfix.CKey, to: rootfix.AKey, moved: true, base: "base-old"},
		{
			name:  "falls back to the new tip when the old parent shares no base",
			key:   rootfix.CKey,
			to:    rootfix.AKey,
			moved: true,
			base:  "base-tip",
			setup: func(w *rootfix.World) {
				delete(w.Scripts, "/w/c merge-base main feat/c")
			},
		},
		{
			name:    "a conflict leaves the move standing and finishes as conflicts pending",
			key:     rootfix.CKey,
			to:      rootfix.AKey,
			moved:   true,
			base:    "base-old",
			Outcome: plan.Outcome{ConflictsPending: true},
			Note:    "conflicts pending",
		},
		{name: "dropping onto the current parent changes nothing", key: rootfix.CKey, to: rootfix.RepoKey},
		{name: "dropping into a user folder of the same owned parent changes nothing", key: rootfix.UnderUser, to: rootfix.AKey},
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
	w := rootfix.NewWorld()
	w.Script("/w/a", "tip-a", "rev-parse", "HEAD")
	w.Script("/w/c", "base-old", "merge-base", "main", "feat/c")
	w.Faults[tc.fault] = rootfix.ErrBoom
	if tc.fault == "tip" {
		delete(w.Faults, tc.fault)
		delete(w.Scripts, "/w/a rev-parse HEAD")
	}
	if tc.fault == "base" {
		delete(w.Faults, tc.fault)
		delete(w.Scripts, "/w/c merge-base main feat/c")
	}
	_, err := w.Service().Reparent(reparent.Request{Space: rootfix.Space, Key: rootfix.CKey, ToOwnedKey: rootfix.AKey})
	if err == nil {
		t.Fatalf("reparent: want a failure")
	}
	if !w.Operation.Failed {
		t.Fatalf("operation = %+v, want failed", w.Operation)
	}
	if want := []string{"wt:c=busy:Moving", "wt:c=ready:"}; !slices.Equal(w.States, want) {
		t.Fatalf("states = %v, want %v", w.States, want)
	}
	if len(w.Moves) != 0 {
		t.Fatalf("moves = %v, want none", w.Moves)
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
	w := rootfix.NewWorld()
	w.Script("/w/a", "tip-a", "rev-parse", "HEAD")
	w.Script("/w/c", "base-old", "merge-base", "main", "feat/c")
	w.Faults["move"] = rootfix.ErrBoom
	_, err := w.Service().Reparent(reparent.Request{Space: rootfix.Space, Key: rootfix.CKey, ToOwnedKey: rootfix.AKey})
	if !errors.Is(err, rootfix.ErrBoom) || !w.Operation.Failed {
		t.Fatalf("err = %v, operation = %+v", err, w.Operation)
	}
}
