package inventory_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	domaintool "github.com/char2cs/crowbar/api/internal/domain/tool"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/directory"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/inventory"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/tool"
)

type fakeInstalled []domainextension.ID

func (f fakeInstalled) Installed() []domainextension.ID { return f }

type fakeTools map[domainextension.ID][]tool.Definition

func (f fakeTools) Tools(
	id domainextension.ID,
) []tool.Definition {
	return f[id]
}

type fakeRegistrations struct {
	fakeLister
	fakeInstalled
	fakeDeclarations
	fakeGrants
	fakeTools
}

type fakeGrants struct {
	held map[domainextension.ID][]grant.Grant
	err  error
}

func (f fakeGrants) ListGrants(
	_ context.Context,
	id domainextension.ID,
) (
	[]grant.Grant,
	error,
) {
	return f.held[id], f.err
}

type fakeDeclarations map[domainextension.ID]directory.Declaration

func (f fakeDeclarations) Lookup(
	id domainextension.ID,
) (
	directory.Declaration,
	bool,
) {
	held, ok := f[id]
	return held, ok
}

func declared(
	name string,
	description string,
) directory.Declaration {
	return directory.Declaration{
		Offer:     contribution.Offer{Entry: contribution.Entry{Name: name, Description: description}},
		Available: true,
	}
}

func declaredUnavailable(
	name string,
) directory.Declaration {
	held := declared(name, "")
	held.Available = false
	return held
}

func held(
	mcp grant.State,
	process grant.State,
) []grant.Grant {
	return []grant.Grant{{Capability: grant.MCP, State: mcp}, {Capability: grant.Process("git"), State: process}}
}

var errRead = errors.New("read failed")

type testToolServersExtensionsCase struct {
	name    string
	grants  fakeGrants
	tools   fakeTools
	decls   fakeDeclarations
	want    []domaintool.Server
	wantErr error
}

func TestToolServersExtensions(t *testing.T) {
	tests := []testToolServersExtensionsCase{
		{
			name: "enabled and granted extension carries its tools",
			grants: fakeGrants{held: map[domainextension.ID][]grant.Grant{
				"alpha": held(grant.Approved, grant.Approved),
				"beta":  held(grant.Revoked, grant.Approved),
			}},
			tools: fakeTools{"alpha": {{Name: "status", Description: "reads status", Schema: []byte(`{}`)}}},
			decls: fakeDeclarations{"alpha": declared("Alpha", ""), "beta": declaredUnavailable("Beta")},
			want: []domaintool.Server{
				{ID: "alpha", Enabled: true, Granted: true, Hermes: true, Tools: []domaintool.Tool{{Name: "status", Description: "reads status", InputSchema: []byte(`{}`)}}},
				{ID: "beta"},
			},
		},
		{
			name:   "a revoked process grant keeps the tools",
			grants: fakeGrants{held: map[domainextension.ID][]grant.Grant{"alpha": held(grant.Approved, grant.Revoked), "beta": held(grant.Revoked, grant.Approved)}},
			tools:  fakeTools{},
			decls:  fakeDeclarations{},
			want:   []domaintool.Server{{ID: "alpha", Granted: true}, {ID: "beta"}},
		},
		{
			name:   "an extension without the mcp grant has no tools",
			grants: fakeGrants{held: map[domainextension.ID][]grant.Grant{"alpha": {{Capability: grant.Process("git"), State: grant.Approved}}}},
			tools:  fakeTools{},
			decls:  fakeDeclarations{},
			want:   []domaintool.Server{{ID: "alpha"}, {ID: "beta"}},
		},
		{
			name:    "grants cannot be read",
			grants:  fakeGrants{err: errRead},
			tools:   fakeTools{},
			decls:   fakeDeclarations{},
			wantErr: errRead,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testToolServersExtensionsCase) run(
	t *testing.T,
) {
	servers := inventory.NewToolServers(fakeRegistrations{
		fakeInstalled:    fakeInstalled{"alpha", "beta"},
		fakeDeclarations: tt.decls,
		fakeGrants:       tt.grants,
		fakeTools:        tt.tools,
	})

	got, err := servers.Extensions(context.Background())

	if tt.wantErr != nil {
		require.ErrorIs(t, err, tt.wantErr)
		return
	}
	require.NoError(t, err)
	assert.Equal(t, tt.want, got)
}
