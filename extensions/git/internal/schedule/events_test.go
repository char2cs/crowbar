package schedule_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/chat"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/pr"
)

func TestEventsKeysAreTheRoutedNames(t *testing.T) {
	got := make([]string, 0, 7)
	for name := range newWorld().service().Events() {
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

func TestTimerEventsRunTheirJobInTheCallsSpace(t *testing.T) {
	cases := map[string]timerCase{
		"timer:forge-poll":  {polled: 1},
		"timer:origin-sync": {fetched: 1},
		"timer:pr-sweep":    {},
	}
	for name, tc := range cases {
		w := newWorld(worktree("a", "feat-a"))
		err := w.service().Events()[name](invocation.Call{SpaceID: space}, invocation.Event{Name: name})
		if err != nil {
			t.Fatalf("%s = %v", name, err)
		}
		if len(w.vcs.fetched) != tc.fetched || len(w.forge.asked) != tc.polled {
			t.Fatalf("%s fetched=%v polled=%v", name, w.vcs.fetched, w.forge.asked)
		}
	}
}

func TestThreadEventsPlaceChipsOfTheCallsThread(t *testing.T) {
	for _, name := range []string{"thread.created", "thread.moved"} {
		w := newWorld(worktree("a", "feat-a"))
		w.threads.known["t1"] = chat.Thread{ID: "t1", Owned: "a"}
		call := invocation.Call{SpaceID: space, ThreadID: "t1"}
		if err := w.service().Events()[name](call, invocation.Event{Name: name}); err != nil {
			t.Fatalf("%s = %v", name, err)
		}
		if want := []placed{{folder: "a", threads: []string{"t1"}}}; !slices.EqualFunc(w.chips.placed, want, samePlace) {
			t.Fatalf("%s placed = %v", name, w.chips.placed)
		}
	}
}

func TestThreadOpenedEventPollsTheThreadsBranch(t *testing.T) {
	w := newWorld(worktree("a", "feat-a"))
	w.threads.known["t1"] = chat.Thread{ID: "t1", Owned: "a"}
	w.forge.pulls["feat-a"] = &pr.PullRequest{Status: "open"}
	call := invocation.Call{SpaceID: space, ThreadID: "t1"}
	if err := w.service().Events()["thread.opened"](call, invocation.Event{Name: "thread.opened"}); err != nil {
		t.Fatalf("opened = %v", err)
	}
	if want := []pulled{{folder: "a", pull: pr.PullOpen}}; !slices.Equal(w.chips.pulls, want) {
		t.Fatalf("pulls = %v", w.chips.pulls)
	}
}

func TestFolderDeletedEventCleansTheCallsFolder(t *testing.T) {
	w := newWorld()
	w.storage.keys = []string{"locks/wt-a"}
	call := invocation.Call{SpaceID: space, FolderID: "id-a", FolderKey: "wt-a"}
	if err := w.service().Events()["folder.deleted"](call, invocation.Event{Name: "folder.deleted"}); err != nil {
		t.Fatalf("deleted = %v", err)
	}
	if !slices.Equal(w.storage.deleted, []string{"locks/wt-a"}) {
		t.Fatalf("deleted = %v", w.storage.deleted)
	}
}

func TestFolderDeletedEventLeavesAFolderWithoutAKeyAlone(t *testing.T) {
	w := newWorld()
	w.storage.keys = []string{"locks/"}
	call := invocation.Call{SpaceID: space, FolderID: "id-a"}
	if err := w.service().Events()["folder.deleted"](call, invocation.Event{Name: "folder.deleted"}); err != nil {
		t.Fatalf("deleted = %v", err)
	}
	if len(w.storage.deleted) != 0 {
		t.Fatalf("deleted = %v", w.storage.deleted)
	}
}

func TestEventsWithoutContextAreInvalid(t *testing.T) {
	cases := map[string]invocation.Call{
		"folder.deleted":    {SpaceID: space},
		"thread.created":    {SpaceID: space},
		"thread.opened":     {ThreadID: "t1"},
		"thread.moved":      {},
		"timer:forge-poll":  {},
		"timer:origin-sync": {},
		"timer:pr-sweep":    {},
	}
	for name, call := range cases {
		err := newWorld().service().Events()[name](call, invocation.Event{Name: name})
		if problem.AsError(err).Kind != problem.KindInvalid {
			t.Fatalf("%s = %v, want invalid", name, err)
		}
	}
}

func samePlace(
	a placed,
	b placed,
) bool {
	return a.folder == b.folder && slices.Equal(a.threads, b.threads)
}
