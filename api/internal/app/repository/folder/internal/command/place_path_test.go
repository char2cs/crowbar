package command_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

func TestFolderByPath(t *testing.T) {
	layout := tree.Empty(testSpace)
	for _, id := range []string{"a", "b"} {
		made := newFolder(t, testSpace, id, noParent, userOwner)
		made.Path = "/work/" + id
		inserted, err := layout.InsertFolder(made, endOfLevel)
		require.NoError(t, err)
		layout = inserted
	}
	cases := []struct {
		name  string
		path  string
		want  string
		found bool
	}{
		{"first folder", "/work/a", "a", true},
		{"second folder", "/work/b", "b", true},
		{"no folder", "/work/c", "", false},
		{"empty path", "", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, found := command.FolderByPath(layout, tc.path)

			assert.Equal(t, tc.found, found)
			assert.Equal(t, tc.want, got.ID)
		})
	}
}
