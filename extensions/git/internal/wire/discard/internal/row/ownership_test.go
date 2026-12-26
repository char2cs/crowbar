package row_test

import (
	"testing"

	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/discard"
)

type ownsCase struct {
	name string
	path string
	want bool
}

func checkOwns(
	t *testing.T,
	tc ownsCase,
) {
	t.Helper()
	roots := func() []string { return []string{"/home/.crowbar/projects", "/alloc/"} }
	deps := wire.NewDeps(wire.Ports{Roots: roots})
	if got := deps.Ownership.Owns(tc.path); got != tc.want {
		t.Fatalf("owns(%q) = %v, want %v", tc.path, got, tc.want)
	}
}

func TestOwnershipFollowsTheWorktreeRoots(t *testing.T) {
	cases := []ownsCase{
		{"below a root", "/home/.crowbar/projects/app/wt", true},
		{"below a trailing-slash root", "/alloc/wt", true},
		{"the root itself", "/home/.crowbar/projects", false},
		{"a sibling with the same prefix", "/home/.crowbar/projects-old/wt", false},
		{"outside every root", "/work/app", false},
		{"empty", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { checkOwns(t, tc) })
	}
}

func TestOwnershipWithoutRootsOwnsNothing(t *testing.T) {
	deps := wire.NewDeps(wire.Ports{Roots: func() []string { return nil }})
	if deps.Ownership.Owns("/alloc/wt") {
		t.Fatal("owns with no roots")
	}
}
