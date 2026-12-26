package place_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/place"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

func TestFolderByPath(t *testing.T) {
	tree := domaintree.Empty(TestSpace)
	for _, id := range []string{"a", "b"} {
		made := NewFolder(t, TestSpace, id, NoParent, UserOwner)
		made.Path = "/work/" + id
		inserted, err := tree.InsertFolder(made, EndOfLevel)
		require.NoError(t, err)
		tree = inserted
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
			got, found := place.FolderByPath(tree, tc.path)

			assert.Equal(t, tc.found, found)
			assert.Equal(t, tc.want, got.ID)
		})
	}
}
