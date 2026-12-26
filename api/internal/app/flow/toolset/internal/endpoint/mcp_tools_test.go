package endpoint_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/toolset/internal/endpoint"
	"github.com/char2cs/crowbar/api/internal/domain/tool"
)

func TestListerToolsCarryTheRegistrysDefinitions(t *testing.T) {
	declared := []tool.Tool{{Name: "branch_out", Description: "Cuts a branch", InputSchema: json.RawMessage(`{"type":"object"}`)}}

	tools := endpoint.MCPTools(declared)

	require.Len(t, tools, 1)
	assert.Equal(t, "branch_out", tools[0].Name)
	assert.Equal(t, "Cuts a branch", tools[0].Description)
	assert.JSONEq(t, `{"type":"object"}`, string(tools[0].InputSchema))
}
