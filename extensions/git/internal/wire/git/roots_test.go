package git_test

import (
	"errors"
	"slices"
	"testing"

	port "github.com/char2cs/crowbar/extensions/git/internal/worktree/port"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/git"
)

type spaces struct {
	roots   map[string][]string
	failure error
}

func (s spaces) Roots(spaceID string) (
	roots []string,
	err error,
) {
	return s.roots[spaceID], s.failure
}

type rootsCase struct {
	name  string
	space string
	want  []string
}

func (tc rootsCase) run(
	call *invocation.Call,
	roots port.Roots,
) func(t *testing.T) {
	return func(t *testing.T) {
		call.SpaceID = tc.space
		if got := roots(); !slices.Equal(got, tc.want) {
			t.Fatalf("roots = %v, want %v", got, tc.want)
		}
	}
}

func TestRootsFollowTheCallsSpace(t *testing.T) {
	space := spaces{roots: map[string][]string{
		"s1": {"/h/.crowbar/spaces/s1/git"},
		"s2": {"/h/.crowbar/spaces/s2/git", "/h/projects"},
	}}
	call := invocation.Call{SpaceID: "s1"}
	roots := wire.NewRoots(func() invocation.Call { return call }, space)
	cases := []rootsCase{
		{name: "first space", space: "s1", want: []string{"/h/.crowbar/spaces/s1/git"}},
		{name: "second space on the next call", space: "s2", want: []string{"/h/.crowbar/spaces/s2/git", "/h/projects"}},
		{name: "unknown space", space: "s3"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run(&call, roots))
	}
}

func TestRootsOwnNothingWhenTheSpaceCannotBeRead(t *testing.T) {
	space := spaces{roots: map[string][]string{"s1": {"/h/git"}}, failure: errors.New("boom")}
	roots := wire.NewRoots(func() invocation.Call { return invocation.Call{SpaceID: "s1"} }, space)
	if got := roots(); got != nil {
		t.Fatalf("roots = %v, want none", got)
	}
}
