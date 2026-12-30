package wire_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/checkout/note"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire"
	"github.com/char2cs/crowbar/extensions/guest/invocation"
)

type notes struct {
	held    []note.Note
	failure error
}

func (n notes) Find(
	string,
	string,
) (
	held note.Note,
	found bool,
	err error,
) {
	return held, false, n.failure
}

func (n notes) List(string) (
	held []note.Note,
	err error,
) {
	return n.held, n.failure
}

type notedCase struct {
	name  string
	notes notes
	want  []string
}

func (tc notedCase) run(t *testing.T) {
	roots := wire.NewNotedRoots(func() invocation.Call { return invocation.Call{SpaceID: "s"} }, tc.notes)
	if got := roots(); !slices.Equal(got, tc.want) {
		t.Fatalf("roots = %v, want %v", got, tc.want)
	}
}

func TestTheDirectoriesOfNotedCheckoutsAreRoots(t *testing.T) {
	cases := []notedCase{
		{name: "noted", notes: notes{held: []note.Note{{Path: "/a/x/pr-1"}, {Path: "/a/y/pr-2"}}}, want: []string{"/a/x", "/a/y"}},
		{name: "a book that fails names none", notes: notes{failure: errors.New("boom")}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
