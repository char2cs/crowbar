package grant_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
)

func TestCapabilityConstructors(t *testing.T) {
	assert.Equal(t, grant.Capability("process:git"), grant.Process("git"))
	assert.Equal(t, grant.Capability("net:a.com"), grant.Net("a.com"))
	assert.Equal(t, grant.Capability("use:crowbar:forge/hosting"), grant.Use("crowbar:forge/hosting"))
}

type testParseIDCase struct {
	name       string
	id         string
	extension  string
	capability grant.Capability
	bad        bool
}

func TestParseID(t *testing.T) {
	tests := []testParseIDCase{
		{"a capability id", "git:fs:read-write", "git", grant.FSReadWrite, false},
		{"no separator", "git", "", "", true},
		{"no capability", "git:", "", "", true},
		{"bad owner", "Bad Owner:mcp", "", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testParseIDCase) run(
	t *testing.T,
) {
	extension, granted, err := grant.ParseID(tt.id)

	if tt.bad {
		require.ErrorIs(t, err, grant.ErrUnknown)
		return
	}
	require.NoError(t, err)
	assert.Equal(t, tt.extension, extension.String())
	assert.Equal(t, tt.capability, granted)
}

func TestDiffListsWhatTheNextAskAdds(t *testing.T) {
	previous := grant.Ask{Capabilities: []grant.Capability{grant.MCP}}
	next := grant.Ask{Capabilities: []grant.Capability{grant.MCP, grant.Secret}}

	assert.Equal(t, []grant.Capability{grant.Secret}, grant.Diff(previous, next).Grants)
	assert.True(t, grant.Diff(next, next).Empty())
}
