package inbound_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/inbound"
)

func TestPathFromURIStripsTheFileScheme(t *testing.T) {
	cases := []struct {
		name string
		uri  string
		want string
	}{
		{name: "file scheme", uri: "file:///home/user/project/main.go", want: "/home/user/project/main.go"},
		{name: "bare path", uri: "/home/user/project/main.go", want: "/home/user/project/main.go"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, inbound.PathFromURI(tc.uri))
		})
	}
}

func TestURIFromPathAddsTheFileScheme(t *testing.T) {
	assert.Equal(t, "file:///home/user/project/main.go", inbound.URIFromPath("/home/user/project/main.go"))
}

func TestURIAndPathRoundTrip(t *testing.T) {
	const original = "/home/user/project/main.go"
	assert.Equal(t, original, inbound.PathFromURI(inbound.URIFromPath(original)))
}

func TestWorkspaceRelPathRelativisesOnlyPathsInsideTheWorktree(t *testing.T) {
	cases := []struct {
		name     string
		worktree string
		path     string
		want     string
	}{
		{name: "inside the worktree", worktree: "/w", path: "/w/pkg/a.go", want: "pkg/a.go"},
		{name: "outside the worktree stays absolute", worktree: "/w", path: "/other/a.go", want: "/other/a.go"},
		{name: "no worktree keeps the path", worktree: "", path: "/w/a.go", want: "/w/a.go"},
		{name: "relative input stays relative", worktree: "/w", path: "pkg/a.go", want: "pkg/a.go"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, inbound.WorkspaceRelPath(tc.worktree, tc.path))
		})
	}
}
