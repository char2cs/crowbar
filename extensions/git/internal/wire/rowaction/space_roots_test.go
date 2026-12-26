package rowaction_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/host/space"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/rowaction"
)

var errNoSpace = errors.New("no space")

type spaces struct {
	failure error
}

func (s spaces) Get(id string) (
	space.Space,
	error,
) {
	return space.Space{ID: id, Root: "/work"}, s.failure
}

func (s spaces) List() []space.Space {
	return nil
}

type rootCase struct {
	name    string
	failure error
	want    string
}

func (tc rootCase) run(t *testing.T) {
	root, err := wire.NewSpaces(spaces{failure: tc.failure}).Root("s1")
	if root != tc.want || !errors.Is(err, tc.failure) {
		t.Fatalf("root = %q, %v", root, err)
	}
}

func TestSpacesGivesTheRootOfTheSpace(t *testing.T) {
	cases := []rootCase{
		{name: "known", want: "/work"},
		{name: "unknown", failure: errNoSpace},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
