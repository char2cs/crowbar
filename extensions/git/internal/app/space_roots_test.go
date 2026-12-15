package app_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/app"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
)

func TestSpaceRootsAreTheRootOfTheSpaceAskedFor(t *testing.T) {
	known := []types.SpaceInfo{{ID: "s1", Name: "One", Root: "/work/one"}, {ID: "s2", Name: "Two", Root: "/work/two"}}
	cases := []struct {
		name    string
		space   string
		want    []string
		wantErr bool
	}{
		{"first Space", "s1", []string{"/work/one"}, false},
		{"second Space", "s2", []string{"/work/two"}, false},
		{"unknown Space", "s3", nil, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			roots := app.NewSpaceRoots(tspaceTableOver(known, types.ErrorNotFound("s3")))
			got, err := roots.Roots(tc.space)
			if (err != nil) != tc.wantErr || !slices.Equal(got, tc.want) {
				t.Fatalf("roots = %v, err = %v", got, err)
			}
		})
	}
}
