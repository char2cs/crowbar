package space_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/app/double/world"
	"github.com/char2cs/crowbar/extensions/git/internal/app/space"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	hostspace "github.com/char2cs/crowbar/extensions/git/internal/host/space"
)

type rootsAreTheRootOfTheSpaceAskedForCase struct {
	name    string
	space   string
	want    []string
	wantErr bool
}

func TestRootsAreTheRootOfTheSpaceAskedFor(t *testing.T) {
	known := []types.SpaceInfo{{ID: "s1", Root: "/work/one"}, {ID: "s2", Root: "/work/two"}}
	roots := space.Roots{Spaces: hostspace.New(world.SpaceTable(known, types.ErrorNotFound("s3")))}
	tests := []rootsAreTheRootOfTheSpaceAskedForCase{
		{name: "first", space: "s1", want: []string{"/work/one"}},
		{name: "second", space: "s2", want: []string{"/work/two"}},
		{name: "unknown", space: "s3", wantErr: true},
	}
	verify := func(
		t *testing.T,
		tc rootsAreTheRootOfTheSpaceAskedForCase,
	) {
		got, err := roots.Roots(tc.space)
		if (err != nil) != tc.wantErr || !slices.Equal(got, tc.want) {
			t.Fatalf("Roots = %v, %v", got, err)
		}
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			verify(t, tc)
		})
	}
}
