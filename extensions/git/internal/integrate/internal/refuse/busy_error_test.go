package refuse_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/refuse"
)

func TestBusyErrorNamesTheFolder(t *testing.T) {
	cases := []struct {
		name string
		key  string
		want string
	}{
		{name: "a worktree", key: "wt:a", want: "Something in here is busy; try again when it is done: wt:a"},
		{name: "no key", want: "Something in here is busy; try again when it is done: "},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := (refuse.BusyError{Key: tc.key}).Error(); got != tc.want {
				t.Fatalf("error = %q, want %q", got, tc.want)
			}
		})
	}
}
