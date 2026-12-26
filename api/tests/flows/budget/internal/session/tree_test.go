package session

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

const readTree = `{"data":{"folders":[{"id":"r","owner":"git","path":"/repo","forThread":"a","state":{"kind":"ready"}},{"id":"w","owner":"git","parentId":"r","path":"/wt","forThread":"b","state":{"kind":"ready"}},{"id":"u","owner":"git","parentId":"r","path":"/busy","forThread":"c","state":{"kind":"busy"}}],"threads":[{"thread":"a"},{"thread":"b"}]}}`

func TestReadTree(t *testing.T) {
	tree, err := ReadTree(context.Background(), sessionOn(t, spaceServer(readTree)), "s1")
	require.NoError(t, err)
	require.Equal(t, 5, tree.Rows())
	repo, found := tree.Repository()
	require.True(t, found)
	require.Equal(t, "r", repo)
	folder, path, found := tree.WorktreeOf("b")
	require.True(t, found)
	require.Equal(t, []string{"w", "/wt"}, []string{folder, path})
	_, _, found = tree.WorktreeOf("c")
	require.False(t, found)
}

func TestReadTreeFailsOnABadStatus(t *testing.T) {
	_, err := ReadTree(context.Background(), sessionOn(t, statusHandler(http.StatusNotFound)), "s1")
	require.ErrorIs(t, err, ErrStatus)
}

func TestTreeRequest(t *testing.T) {
	require.Equal(t, "/v1/spaces/s1/tree", TreeRequest("s1").Path)
}
