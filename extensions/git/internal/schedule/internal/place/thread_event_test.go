package place_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule/chat"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/place"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/pull"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/seat"
	"github.com/char2cs/crowbar/extensions/git/tests/planner"
)

func handlerOf(w *planner.World) place.Handler {
	return place.New(w.Deps(), seat.New(w, w), pull.New(w.Deps()))
}

type threadCase struct {
	name   string
	owned  string
	handle func(place.Handler) error
	did    []string
}

func opened(handler place.Handler) error {
	return handler.ThreadOpened(planner.Space, "t1")
}

func placed(handler place.Handler) error {
	return handler.ThreadPlaced(planner.Space, "t1")
}

func (tc threadCase) run(t *testing.T) {
	w := planner.New(planner.Worktree("feat", planner.Repo))
	w.Known["t1"] = chat.Thread{ID: "t1", Owned: tc.owned}
	if err := tc.handle(handlerOf(w)); err != nil || !slices.Equal(w.Did, tc.did) {
		t.Fatalf("did = %v, %v, want %v", w.Did, err, tc.did)
	}
}

func TestAThreadConcernsOnlyTheBranchItSitsOn(t *testing.T) {
	cases := []threadCase{
		{name: "opened on a branch", owned: "feat", handle: opened, did: []string{"poll feat"}},
		{name: "opened on the repository", owned: planner.Repo, handle: opened},
		{name: "opened elsewhere", handle: opened},
		{name: "placed on a branch", owned: "feat", handle: placed, did: []string{"spread fs.changed feat"}},
		{name: "placed on the repository", owned: planner.Repo, handle: placed, did: []string{"spread fs.changed repo"}},
		{name: "placed elsewhere", handle: placed, did: []string{"clear thread t1 thread-header.chips"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestAThreadEventReportsFailures(t *testing.T) {
	cases := map[string]string{"thread": "", "spread": "feat", "clear": ""}
	for name, owned := range cases {
		w := planner.New(planner.Worktree("feat", planner.Repo))
		w.Known["t1"] = chat.Thread{ID: "t1", Owned: owned}
		w.Failures[name] = planner.ErrFault
		if err := placed(handlerOf(w)); !errors.Is(err, planner.ErrFault) {
			t.Fatalf("%s: err = %v", name, err)
		}
	}
	w := planner.New()
	w.Failures["thread"] = planner.ErrFault
	if err := opened(handlerOf(w)); !errors.Is(err, planner.ErrFault) {
		t.Fatalf("opened: err = %v", err)
	}
}
