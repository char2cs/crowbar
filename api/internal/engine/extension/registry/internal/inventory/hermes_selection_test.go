package inventory_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/inventory"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/tool"
)

func crowd(
	revoked domainextension.ID,
) inventory.ToolServers {
	installed := fakeInstalled{}
	grants := map[domainextension.ID][]grant.Grant{}
	tools := fakeTools{}
	decls := fakeDeclarations{}
	ids := []domainextension.ID{"git", "zed"}
	for index := range 15 {
		ids = append(ids, domainextension.ID(fmt.Sprintf("e%02d", index+1)))
	}
	for _, id := range ids {
		installed = append(installed, id)
		grants[id] = held(grant.Approved, grant.Approved)
		tools[id] = []tool.Definition{{Name: "run"}}
		decls[id] = declared(id.String(), "")
	}
	if revoked != "" {
		grants[revoked] = held(grant.Revoked, grant.Approved)
	}
	return inventory.NewToolServers(fakeRegistrations{
		fakeInstalled:    installed,
		fakeDeclarations: decls,
		fakeGrants:       fakeGrants{held: grants},
		fakeTools:        tools,
	})
}

type selectionCase struct {
	name    string
	revoked domainextension.ID
	left    []domainextension.ID
}

func TestHermesSelection(t *testing.T) {
	tests := []selectionCase{
		{name: "the first fifteen in installed order", left: []domainextension.ID{"e14", "e15"}},
		{name: "a revoked mcp grant takes no slot", revoked: "e01", left: []domainextension.ID{"e15"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func (tt selectionCase) check(t *testing.T) {
	servers := crowd(tt.revoked)
	listed, err := servers.Extensions(context.Background())
	require.NoError(t, err)

	var included int
	var left []domainextension.ID
	for _, server := range listed {
		id := domainextension.ID(server.ID)
		out, err := servers.LeftOut(context.Background(), id)
		require.NoError(t, err)
		assert.False(t, out && server.Hermes, server.ID)
		if out {
			left = append(left, id)
		}
		if server.Hermes {
			included++
		}
	}
	assert.Equal(t, 15, included)
	assert.ElementsMatch(t, tt.left, left)
}

func TestLeftOutReportsGrantsItCannotRead(t *testing.T) {
	servers := inventory.NewToolServers(fakeRegistrations{
		fakeInstalled: fakeInstalled{"git"},
		fakeGrants:    fakeGrants{err: errRead},
		fakeTools:     fakeTools{},
	})

	_, err := servers.LeftOut(context.Background(), "git")

	require.ErrorIs(t, err, errRead)
}
