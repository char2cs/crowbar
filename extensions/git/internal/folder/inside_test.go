package folder_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
)

func TestInside(t *testing.T) {
	tests := []struct {
		name string
		root string
		path string
		want bool
	}{
		{name: "the root", root: "/work", path: "/work", want: true},
		{name: "below the root", root: "/work", path: "/work/app", want: true},
		{name: "beside the root", root: "/work", path: "/workshop/app"},
		{name: "above the root", root: "/work", path: "/"},
		{name: "a parent segment", root: "/work", path: "/work/../etc"},
		{name: "below the filesystem root", root: "/", path: "/work/app", want: true},
		{name: "relative against absolute", root: "/work", path: "app"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := folder.Inside(tc.root, tc.path); got != tc.want {
				t.Fatalf("Inside(%q, %q) = %v", tc.root, tc.path, got)
			}
		})
	}
}
