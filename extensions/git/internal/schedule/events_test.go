package schedule_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/chat"
	"github.com/char2cs/crowbar/extensions/git/tests/planner"
)

func TestEventsKeysAreTheRoutedNames(t *testing.T) {
	got := make([]string, 0, 7)
	for name := range schedule.New(planner.New().Deps()).Events() {
		got = append(got, name)
	}
	slices.Sort(got)
	want := []string{
		"folder.deleted", "thread.created", "thread.moved", "thread.opened",
		"timer:forge-poll", "timer:origin-sync", "timer:pr-sweep",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("events = %v, want %v", got, want)
	}
}

type eventCase struct {
	name string
	call invocation.Call
	did  string
}

func (tc eventCase) run(t *testing.T) {
	w := planner.New(planner.Worktree("dev", planner.Repo), planner.Worktree("feat", "dev"))
	w.Known["t1"] = chat.Thread{ID: "t1", Owned: "feat"}
	tc.call.SpaceID = planner.Space
	if err := schedule.New(w.Deps()).Events()[tc.name](tc.call, invocation.Event{Name: tc.name}); err != nil {
		t.Fatalf("%s = %v", tc.name, err)
	}
	if len(w.Did) == 0 || w.Did[0] != tc.did {
		t.Fatalf("did = %v, want %s", w.Did, tc.did)
	}
}

func TestAnEventActsOnWhatItsCallNames(t *testing.T) {
	thread, folder := invocation.Call{ThreadID: "t1"}, invocation.Call{FolderKey: "dev", FolderID: "id-dev"}
	cases := []eventCase{
		{name: "thread.created", call: thread, did: "spread fs.changed feat"},
		{name: "thread.moved", call: thread, did: "spread fs.changed feat"},
		{name: "thread.opened", call: thread, did: "poll feat"},
		{name: "timer:forge-poll", call: thread, did: "poll feat"},
		{name: "timer:origin-sync", call: thread, did: "fetch dev"},
		{name: "timer:origin-sync", call: folder, did: "fetch dev"},
		{name: "timer:pr-sweep", did: "spread timer:pr-sweep repo"},
		{name: "timer:pr-sweep", call: folder, did: "poll dev"},
		{name: "folder.deleted", call: folder, did: "delete locks/dev"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestFolderDeletedEventLeavesAFolderWithoutAKeyAlone(t *testing.T) {
	w := planner.New()
	call := invocation.Call{SpaceID: planner.Space, FolderID: "id-a"}
	if err := schedule.New(w.Deps()).Events()["folder.deleted"](call, invocation.Event{}); err != nil || len(w.Did) != 0 {
		t.Fatalf("did = %v, %v", w.Did, err)
	}
}

func TestEventsWithoutContextAreInvalid(t *testing.T) {
	cases := map[string]invocation.Call{
		"folder.deleted":    {SpaceID: planner.Space},
		"thread.created":    {SpaceID: planner.Space},
		"thread.opened":     {ThreadID: "t1"},
		"thread.moved":      {},
		"timer:forge-poll":  {SpaceID: planner.Space},
		"timer:origin-sync": {SpaceID: planner.Space},
		"timer:pr-sweep":    {},
	}
	for name, call := range cases {
		err := schedule.New(planner.New().Deps()).Events()[name](call, invocation.Event{Name: name})
		if problem.AsError(err).Kind != problem.KindInvalid {
			t.Fatalf("%s = %v, want invalid", name, err)
		}
	}
}
