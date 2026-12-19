package standing_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	domaintool "github.com/char2cs/crowbar/api/internal/domain/tool"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/standing"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/tool"
)

type fakeInstalled []domainextension.ID

func (f fakeInstalled) Installed() []domainextension.ID { return f }

type fakeTools map[string][]tool.Definition

func (f fakeTools) Tools(
	id string,
) []tool.Definition {
	return f[id]
}

func TestToolServersExtensions(t *testing.T) {
	tests := []struct {
		name    string
		grants  fakeGrants
		tools   fakeTools
		decls   fakeDeclarations
		want    []domaintool.Server
		wantErr error
	}{
		{
			name: "enabled and granted extension carries its tools",
			grants: fakeGrants{held: map[domainextension.ID][]grant.Grant{
				"alpha": approved(grant.Approved),
				"beta":  approved(grant.Revoked),
			}},
			tools: fakeTools{"alpha": {{Name: "status", Description: "reads status", Schema: []byte(`{}`)}}},
			decls: fakeDeclarations{"alpha": declared("Alpha", "", true), "beta": declared("Beta", "", false)},
			want: []domaintool.Server{
				{ID: "alpha", Enabled: true, Granted: true, Tools: []domaintool.Tool{{Name: "status", Description: "reads status", InputSchema: []byte(`{}`)}}},
				{ID: "beta"},
			},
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
		t.Run(tt.name, func(t *testing.T) {
			servers := standing.NewToolServers(fakeInstalled{"alpha", "beta"}, tt.decls, tt.grants, tt.tools)

			got, err := servers.Extensions(context.Background())

			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
