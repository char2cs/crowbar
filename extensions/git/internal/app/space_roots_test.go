package app_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/app"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
)

type rootsCase struct {
	name    string
	space   string
	want    []string
	wantErr bool
}

func (tc rootsCase) run(t *testing.T) {
	known := []types.SpaceInfo{{ID: "s1", Name: "One", Root: "/work/one"}, {ID: "s2", Name: "Two", Root: "/work/two"}}
	roots := app.NewSpaceRoots(tspaceTableOver(known, types.ErrorNotFound("s3")))
	got, err := roots.Roots(tc.space)
	if (err != nil) != tc.wantErr || !slices.Equal(got, tc.want) {
		t.Fatalf("roots = %v, err = %v", got, err)
	}
}

func TestSpaceRootsAreTheRootOfTheSpaceAskedFor(t *testing.T) {
	cases := []rootsCase{
		{name: "first Space", space: "s1", want: []string{"/work/one"}},
		{name: "second Space", space: "s2", want: []string{"/work/two"}},
		{name: "unknown Space", space: "s3", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
