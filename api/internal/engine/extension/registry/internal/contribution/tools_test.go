package contribution_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

func TestTools_Contributed(t *testing.T) {
	got, _ := read(t)

	tools := got.Entry.Contributions.Tools
	require.Len(t, tools, 8)
	assert.Equal(t, contribution.Tool{
		Name:        "set_branch_name",
		Description: "Rename this workspace's branch. Call once the task is achieved — the branch name should describe what shipped, not what was asked.",
		Schema:      "tools/set_branch_name.schema.json",
	}, tools[1])
	assert.True(t, tools[5].ReadOnly)
}

func TestTools_SourcesCarrySchemaBytes(t *testing.T) {
	got, _ := read(t)

	require.Len(t, got.Tools, 8)
	assert.Equal(t, "branch_out", got.Tools[0].Name)
	assert.Equal(t, "schema:tools/branch_out.schema.json", string(got.Tools[0].Schema))
	assert.False(t, got.Tools[0].ReadOnly)
	assert.True(t, got.Tools[5].ReadOnly)
}
