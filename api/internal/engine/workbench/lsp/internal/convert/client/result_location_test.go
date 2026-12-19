package client_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/client"
)

func TestLocationsFromResultDecodesArraysAndSingleObjects(t *testing.T) {
	cases := []struct {
		name      string
		raw       string
		wantPaths []string
		wantLine  int
	}{
		{
			name:      "array",
			raw:       `[{"uri":"file:///p/a.go","range":{"start":{"line":1,"character":0},"end":{"line":1,"character":4}}},{"uri":"file:///p/b.go","range":{"start":{"line":2,"character":1},"end":{"line":2,"character":5}}}]`,
			wantPaths: []string{"/p/a.go", "/p/b.go"},
			wantLine:  1,
		},
		{
			name:      "single object",
			raw:       `{"uri":"file:///p/a.go","range":{"start":{"line":1,"character":0},"end":{"line":1,"character":4}}}`,
			wantPaths: []string{"/p/a.go"},
			wantLine:  1,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			locs, err := client.LocationsFromResult(json.RawMessage(tc.raw))
			require.NoError(t, err)
			require.Len(t, locs, len(tc.wantPaths))
			assert.Equal(t, tc.wantPaths, filePaths(locs))
			assert.Equal(t, tc.wantLine, locs[0].Range.Start.Line)
		})
	}
}

func filePaths(
	locs []span.Location,
) (paths []string) {
	paths = make([]string, 0, len(locs))
	for _, loc := range locs {
		paths = append(paths, loc.FilePath)
	}
	return paths
}

func TestLocationsFromResultRejectsMalformedShapes(t *testing.T) {
	for _, raw := range []string{`[123]`, `{"uri":123}`} {
		_, err := client.LocationsFromResult(json.RawMessage(raw))
		assert.Error(t, err, raw)
	}
}
