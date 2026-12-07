package convert_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert"
)

func TestEmptyAndNullResultsDecodeToNothing(t *testing.T) {
	for _, raw := range []json.RawMessage{nil, json.RawMessage(`null`)} {
		locs, err := convert.LocationsFromResult(raw)
		require.NoError(t, err)
		assert.Empty(t, locs)

		edit, err := convert.WorkspaceEditFromResult(raw)
		require.NoError(t, err)
		assert.Empty(t, edit.Changes)
	}
}
