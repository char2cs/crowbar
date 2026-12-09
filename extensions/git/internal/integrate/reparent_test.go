package integrate_test

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate"
	"github.com/char2cs/crowbar/extensions/git/internal/merge"
)

type reparentRefusal struct {
	name    string
	key     string
	to      string
	setup   func(*world)
	refusal string
	busy    bool
	failure error
}

func (tc reparentRefusal) run(t *testing.T) {
	w := newWorld()
	w.script("/w/a", "tip-a", "rev-parse", "HEAD")
	if tc.setup != nil {
		tc.setup(w)
	}
	_, err := w.service().Reparent(integrate.ReparentRequest{Space: space, Key: tc.key, ToOwnedKey: tc.to})
	if !tc.matches(err) {
		t.Fatalf("err = %v, want refusal %q busy %v failure %v", err, tc.refusal, tc.busy, tc.failure)
	}
	if w.didWork() {
		t.Fatalf("a refused move did work: ops=%d moves=%v reparents=%v", w.started, w.moves, w.reparents)
	}
}

func (tc reparentRefusal) matches(err error) bool {
	if tc.busy {
		return isBusy(err)
	}
	if tc.failure != nil {
		return errors.Is(err, tc.failure)
	}
	return refusedWith(err, tc.refusal)
}

func TestReparentRefuses(t *testing.T) {
	cases := []reparentRefusal{
		{name: "a placeholder target", key: cKey, to: holderKey, refusal: "That branch hasn't been checked out yet — try again once it has"},
		{name: "another repository", key: cKey, to: otherKey, refusal: "A row stays in the project home or the repo it belongs to"},
		{name: "a target outside any owned folder", key: cKey, to: "", refusal: "A row stays in the project home or the repo it belongs to"},
		{name: "itself", key: cKey, to: cKey, refusal: "cannot reparent a workspace onto itself"},
		{name: "a branch that has children", key: aKey, to: cKey, refusal: "child has children"},
		{
			name:    "a locked branch",
			key:     cKey,
			to:      aKey,
			refusal: "workspace is locked",
			setup: func(w *world) {
				w.edit(cKey, func(f *integrate.Folder) { f.Locked = true })
			},
		},
		{name: "a row that is not a worktree", key: repoKey, to: aKey, refusal: "This row cannot be moved."},
		{
			name: "a busy branch",
			key:  cKey,
			to:   aKey,
			busy: true,
			setup: func(w *world) {
				w.edit(cKey, func(f *integrate.Folder) { f.Busy = true })
			},
		},
		{
			name:    "a branch with a working thread",
			key:     cKey,
			to:      aKey,
			refusal: "workspace has a working chat",
			setup: func(w *world) {
				w.running[cKey] = true
			},
		},
		{
			name:    "threads that cannot be read",
			key:     cKey,
			to:      aKey,
			failure: errBoom,
			setup: func(w *world) {
				w.faults["running"] = errBoom
			},
		},
		{
			name:    "folders that cannot be listed",
			key:     cKey,
			to:      aKey,
			failure: errBoom,
			setup: func(w *world) {
				w.faults["list"] = errBoom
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
	setup   func(*world)
	outcome merge.Outcome
	moved   bool
	base    string
	note    string
}

func (tc reparentCase) run(t *testing.T) {
	w := newWorld()
	w.outcome = tc.outcome
	w.script("/w/a", "tip-a", "rev-parse", "HEAD")
	w.script("/w/c", "base-old", "merge-base", "main", "feat/c")
	w.script("/w/c", "base-tip", "merge-base", "tip-a", "feat/c")
	if tc.setup != nil {
		tc.setup(w)
	}
	result, err := w.service().Reparent(integrate.ReparentRequest{Space: space, Key: tc.key, ToOwnedKey: tc.to})
	if err != nil {
		t.Fatalf("reparent: %v", err)
	}
	want := integrate.ReparentResult{Moved: tc.moved, ConflictsPending: tc.outcome.ConflictsPending}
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
	w *world,
) {
	if w.didWork() {
		t.Fatalf("a no-op move did work: ops=%d moves=%v reparents=%v", w.started, w.moves, w.reparents)
	}
}

func requireReplayed(
	t *testing.T,
	w *world,
	tc reparentCase,
) {
	if w.operation.kind != "git.reparent" || w.operation.folder != tc.key {
		t.Fatalf("operation = %+v", w.operation)
	}
	if want := saved(tc.key); w.operation.state != want {
		t.Fatalf("saved state = %s, want %s", w.operation.state, want)
	}
	requireFinished(t, w, tc.note)
	if want := []string{tc.key + ">" + tc.to}; !slices.Equal(w.moves, want) {
		t.Fatalf("moves = %v, want %v", w.moves, want)
	}
	wantStates := []string{tc.key + "=busy:Moving", tc.key + "=ready:"}
	if !slices.Equal(w.states, wantStates) {
		t.Fatalf("states = %v, want %v", w.states, wantStates)
	}
	want := []merge.ReparentRequest{{Dir: "/w/c", NewTip: "tip-a", Base: tc.base, Branch: "feat/c"}}
	if !reflect.DeepEqual(w.reparents, want) {
		t.Fatalf("reparents = %+v, want %+v", w.reparents, want)
	}
}

func TestReparent(t *testing.T) {
	cases := []reparentCase{
		{name: "replays onto the new parent from the old parent's fork", key: cKey, to: aKey, moved: true, base: "base-old"},
		{
			name:  "falls back to the new tip when the old parent shares no base",
			key:   cKey,
			to:    aKey,
			moved: true,
			base:  "base-tip",
			setup: func(w *world) {
				delete(w.scripts, "/w/c merge-base main feat/c")
			},
		},
		{
			name:    "a conflict leaves the move standing and finishes as conflicts pending",
			key:     cKey,
			to:      aKey,
			moved:   true,
			base:    "base-old",
			outcome: merge.Outcome{ConflictsPending: true},
			note:    "conflicts pending",
		},
		{name: "dropping onto the current parent changes nothing", key: cKey, to: repoKey},
		{name: "dropping into a user folder of the same owned parent changes nothing", key: underUser, to: aKey},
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
	w := newWorld()
	w.script("/w/a", "tip-a", "rev-parse", "HEAD")
	w.script("/w/c", "base-old", "merge-base", "main", "feat/c")
	w.faults[tc.fault] = errBoom
	if tc.fault == "tip" {
		delete(w.faults, tc.fault)
		delete(w.scripts, "/w/a rev-parse HEAD")
	}
	if tc.fault == "base" {
		delete(w.faults, tc.fault)
		delete(w.scripts, "/w/c merge-base main feat/c")
	}
	_, err := w.service().Reparent(integrate.ReparentRequest{Space: space, Key: cKey, ToOwnedKey: aKey})
	if err == nil {
		t.Fatalf("reparent: want a failure")
	}
	if !w.operation.failed {
		t.Fatalf("operation = %+v, want failed", w.operation)
	}
	if want := []string{"wt:c=busy:Moving", "wt:c=ready:"}; !slices.Equal(w.states, want) {
		t.Fatalf("states = %v, want %v", w.states, want)
	}
	if len(w.moves) != 0 {
		t.Fatalf("moves = %v, want none", w.moves)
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
	w := newWorld()
	w.script("/w/a", "tip-a", "rev-parse", "HEAD")
	w.script("/w/c", "base-old", "merge-base", "main", "feat/c")
	w.faults["move"] = errBoom
	_, err := w.service().Reparent(integrate.ReparentRequest{Space: space, Key: cKey, ToOwnedKey: aKey})
	if !errors.Is(err, errBoom) || !w.operation.failed {
		t.Fatalf("err = %v, operation = %+v", err, w.operation)
	}
}
