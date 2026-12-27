package seat_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule/chat"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/seat"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/row"
	"github.com/char2cs/crowbar/extensions/git/tests/planner"
)

func TestASeatIsTheGitFolderThatOwnsTheThread(t *testing.T) {
	w := planner.New(planner.Worktree("feat", planner.Repo), row.Folder{Key: "notes", Root: "/repo"})
	w.Known["t1"] = chat.Thread{ID: "t1", Owned: "feat"}
	w.Known["t2"] = chat.Thread{ID: "t2", Owned: "notes"}
	w.Known["t3"] = chat.Thread{ID: "t3"}
	finder := seat.New(w, w)
	at, found, err := finder.Of(planner.Space, "t1")
	if err != nil || !found {
		t.Fatalf("t1 = %v, %v", found, err)
	}
	if at.Key != "feat" {
		t.Fatalf("t1 sits in %+v", at)
	}
	for _, thread := range []string{"t2", "t3"} {
		if _, found, err = finder.Of(planner.Space, thread); found || err != nil {
			t.Fatalf("%s = %v, %v", thread, found, err)
		}
	}
}

func TestASeatReportsWhatItCannotRead(t *testing.T) {
	for _, name := range []string{"thread", "outline"} {
		w := planner.New()
		w.Failures[name] = planner.ErrFault
		if _, _, err := seat.New(w, w).Of(planner.Space, "t1"); !errors.Is(err, planner.ErrFault) {
			t.Fatalf("%s: err = %v", name, err)
		}
	}
}
