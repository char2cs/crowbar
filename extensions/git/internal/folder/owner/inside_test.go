package owner_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
)

func TestInside(t *testing.T) {
	tests := []struct {
		name  string
		root  string
		path  string
		check func(*testing.T, string, string)
	}{
		{name: "the root", root: "/work", path: "/work", check: requireInside},
		{name: "below the root", root: "/work", path: "/work/app", check: requireInside},
		{name: "beside the root", root: "/work", path: "/workshop/app", check: requireOutside},
		{name: "above the root", root: "/work", path: "/", check: requireOutside},
		{name: "a parent segment", root: "/work", path: "/work/../etc", check: requireOutside},
		{name: "below the filesystem root", root: "/", path: "/work/app", check: requireInside},
		{name: "relative against absolute", root: "/work", path: "app", check: requireOutside},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.check(t, tc.root, tc.path)
		})
	}
}

func requireInside(
	t *testing.T,
	root string,
	path string,
) {
	t.Helper()
	if !owner.Inside(root, path) {
		t.Fatalf("Inside(%q, %q) = false", root, path)
	}
}

func requireOutside(
	t *testing.T,
	root string,
	path string,
) {
	t.Helper()
	if owner.Inside(root, path) {
		t.Fatalf("Inside(%q, %q) = true", root, path)
	}
}
