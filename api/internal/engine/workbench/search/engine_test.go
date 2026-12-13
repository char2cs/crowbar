package search_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/search"
)

func TestEngine_Search_HonoursItsState(t *testing.T) {
	root := buildRepo(t, map[string]string{
		"a.txt":      "needle\n",
		".git/b.txt": "needle\n",
		"c.txt":      "needle\nneedle\nneedle\n",
	})
	tests := []struct {
		name      string
		exclude   []string
		max       int
		wantCount int
		wantPaths []string
		truncated bool
	}{
		{name: "no exclusion walks everything", max: limit, wantCount: 5, wantPaths: []string{".git/b.txt", "a.txt", "c.txt", "c.txt", "c.txt"}},
		{name: "excluded names are skipped", exclude: []string{".git"}, max: limit, wantCount: 4, wantPaths: []string{"a.txt", "c.txt", "c.txt", "c.txt"}},
		{name: "result limit truncates", exclude: []string{".git"}, max: 2, wantCount: 2, wantPaths: []string{"a.txt", "c.txt"}, truncated: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := search.New(tt.exclude, tt.max).Search(context.Background(), root, search.SearchRequest{Query: "needle"}, nameSkipper{})
			require.NoError(t, err)
			assert.Len(t, resp.Results, tt.wantCount)
			assert.Subset(t, tt.wantPaths, paths(resp.Results))
			assert.Equal(t, tt.truncated, resp.Truncated)
		})
	}
}
