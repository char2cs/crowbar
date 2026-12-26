package refuse_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/refuse"
)

type busyErrorNamesTheFolderCase struct {
	name string
	key  string
	want string
}

func (tc busyErrorNamesTheFolderCase) run(t *testing.T) {
	if got := (refuse.BusyError{Key: tc.key}).Error(); got != tc.want {
		t.Fatalf("error = %q, want %q", got, tc.want)
	}
}

func TestBusyErrorNamesTheFolder(t *testing.T) {
	cases := []busyErrorNamesTheFolderCase{
		{name: "a worktree", key: "wt:a", want: "Something in here is busy; try again when it is done: wt:a"},
		{name: "no key", want: "Something in here is busy; try again when it is done: "},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
