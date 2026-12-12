package toolset_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/toolset"
	"github.com/char2cs/crowbar/api/internal/domain"
)

func TestListerToolsCarryTheRegistrysDefinitions(t *testing.T) {
	extension := served("git")
	extension.Tools = []domain.Tool{{Name: "branch_out", Description: "Cuts a branch", InputSchema: json.RawMessage(`{"type":"object"}`)}}
	lister := toolset.New(fakeRegistry{extensions: []toolset.Extension{extension}}, fakeSwitch{on: true})

	tools, err := lister.Tools(t.Context(), "claude", toolset.CoreServer+"_git")

	require.NoError(t, err)
	require.Len(t, tools, 1)
	assert.Equal(t, "branch_out", tools[0].Name)
	assert.Equal(t, "Cuts a branch", tools[0].Description)
	assert.JSONEq(t, `{"type":"object"}`, string(tools[0].InputSchema))
}
