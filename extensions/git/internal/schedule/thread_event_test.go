package schedule_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
)

type threadEvent func(*schedule.Service, string, string) error

func threadEvents() map[string]threadEvent {
	return map[string]threadEvent{
		"created": (*schedule.Service).ThreadCreated,
		"moved":   (*schedule.Service).ThreadMoved,
	}
}

func samePlace(
	a placed,
	b placed,
) bool {
	return a.folder == b.folder && slices.Equal(a.threads, b.threads)
}

func TestThreadCreatedAndMovedSetChipsOfTheOwningFolder(t *testing.T) {
	for name, event := range threadEvents() {
		w := newWorld(worktree("a", "feat-a"))
		w.threads.known["t1"] = schedule.Thread{ID: "t1", Owned: "a"}
		if err := event(w.service(), space, "t1"); err != nil {
			t.Fatalf("%s = %v", name, err)
		}
		if want := []placed{{folder: "a", threads: []string{"t1"}}}; !slices.EqualFunc(w.chips.placed, want, samePlace) {
			t.Fatalf("%s placed = %v, want %v", name, w.chips.placed, want)
		}
	}
}

func TestThreadCreatedAndMovedClearChipsOutsideGitsFolders(t *testing.T) {
	for name, event := range threadEvents() {
		w := newWorld(worktree("a", "feat-a"))
		w.threads.known["t1"] = schedule.Thread{ID: "t1", Owned: "user-folder"}
		if err := event(w.service(), space, "t1"); err != nil {
			t.Fatalf("%s = %v", name, err)
		}
		if !slices.Equal(w.chips.released, []string{"t1"}) || len(w.chips.placed) != 0 {
			t.Fatalf("%s released = %v, placed = %v", name, w.chips.released, w.chips.placed)
		}
	}
}

type eventFailureCase struct {
	name  string
	owned string
	setup func(*world)
}

func (tc eventFailureCase) run(t *testing.T) {
	w := newWorld(worktree("a", "feat-a"))
	w.threads.known["t1"] = schedule.Thread{ID: "t1", Owned: tc.owned}
	tc.setup(w)
	if err := w.service().ThreadCreated(space, "t1"); !errors.Is(err, errFault) {
		t.Fatalf("err = %v", err)
	}
}

func TestThreadEventsReportFailures(t *testing.T) {
	cases := []eventFailureCase{
		{name: "thread lookup", owned: "a", setup: func(w *world) { w.threads.err = errFault }},
		{name: "folder listing", owned: "a", setup: func(w *world) { w.folders.listErr = errFault }},
		{name: "chip set", owned: "a", setup: func(w *world) { w.chips.err = errFault }},
		{name: "chip release", owned: "none", setup: func(w *world) { w.chips.err = errFault }},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestThreadOpenedPollsTheBranchOfAWorktreeThread(t *testing.T) {
	w := newWorld(worktree("a", "feat-a"))
	w.threads.known["t1"] = schedule.Thread{ID: "t1", Owned: "a"}
	w.forge.pulls["feat-a"] = &schedule.PullRequest{Status: "open"}
	if err := w.service().ThreadOpened(space, "t1"); err != nil {
		t.Fatalf("opened = %v", err)
	}
	if want := []pulled{{folder: "a", pull: schedule.PullOpen}}; !slices.Equal(w.chips.pulls, want) {
		t.Fatalf("pulls = %v, want %v", w.chips.pulls, want)
	}
}

type skippedOpenCase struct {
	name  string
	owned string
}

func (tc skippedOpenCase) run(t *testing.T) {
	repo := schedule.Folder{Key: "repo:/repo", Kind: schedule.KindRepo, Path: "/repo", Branch: "main"}
	w := newWorld(repo, worktree("a", "feat-a"))
	w.threads.known["t1"] = schedule.Thread{ID: "t1", Owned: tc.owned}
	if err := w.service().ThreadOpened(space, "t1"); err != nil {
		t.Fatalf("opened = %v", err)
	}
	if len(w.forge.asked) != 0 {
		t.Fatalf("asked = %v", w.forge.asked)
	}
}

func TestThreadOpenedSkipsThreadsOutsideWorktrees(t *testing.T) {
	cases := []skippedOpenCase{
		{name: "user folder", owned: "user-folder"},
		{name: "repo folder", owned: "repo:/repo"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestThreadOpenedReportsAThreadLookupFailure(t *testing.T) {
	w := newWorld(worktree("a", "feat-a"))
	w.threads.err = errFault
	if err := w.service().ThreadOpened(space, "t1"); !errors.Is(err, errFault) {
		t.Fatalf("err = %v", err)
	}
}
