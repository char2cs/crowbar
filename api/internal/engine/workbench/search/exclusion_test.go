package search_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/search"
)

func TestEngine_Replace_SkipsExcludedNames(t *testing.T) {
	root := buildRepo(t, map[string]string{"a.txt": "old\n", ".git/b.txt": "old\n"})

	err := search.New([]string{".git"}, limit).Replace(context.Background(), root, search.ReplaceRequest{Query: "old", Replacement: "new"}, nameSkipper{})

	require.NoError(t, err)
	resp, err := search.New(nil, limit).Search(context.Background(), root, search.SearchRequest{Query: "new"}, nameSkipper{})
	require.NoError(t, err)
	assert.Equal(t, []string{"a.txt"}, paths(resp.Results))
}
