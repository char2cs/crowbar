package standing_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/standing"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/tool"
)

type fakeInstalled []domain.ExtensionID

func (f fakeInstalled) Installed() []domain.ExtensionID { return f }

type fakeTools map[string][]tool.Definition

func (f fakeTools) Tools(
	id string,
) []tool.Definition {
	return f[id]
}

func TestToolServersExtensions(t *testing.T) {
	grants := fakeGrants{held: map[domain.ExtensionID][]grant.Grant{
		"alpha": approved(grant.Approved),
		"beta":  approved(grant.Revoked),
	}}
	tools := fakeTools{"alpha": {{Name: "status", Description: "reads status", Schema: []byte(`{}`)}}}
	decls := fakeDeclarations{"alpha": declared("Alpha", "", true), "beta": declared("Beta", "", false)}

	got, err := standing.NewToolServers(fakeInstalled{"alpha", "beta"}, decls, grants, tools).Extensions(context.Background())

	require.NoError(t, err)
	assert.Equal(t, []domain.ToolServer{
		{ID: "alpha", Enabled: true, Granted: true, Tools: []domain.Tool{{Name: "status", Description: "reads status", InputSchema: []byte(`{}`)}}},
		{ID: "beta"},
	}, got)
}

func TestToolServersExtensionsFailsWhenGrantsCannotBeRead(t *testing.T) {
	servers := standing.NewToolServers(fakeInstalled{"alpha"}, fakeDeclarations{}, fakeGrants{err: errRead}, fakeTools{})

	_, err := servers.Extensions(context.Background())

	require.ErrorIs(t, err, errRead)
}
