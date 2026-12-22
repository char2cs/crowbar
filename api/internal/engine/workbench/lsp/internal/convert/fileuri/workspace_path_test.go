package fileuri_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/fileuri"
)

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
			assert.Equal(t, tc.want, fileuri.WorkspaceRelPath(tc.worktree, tc.path))
		})
	}
}
