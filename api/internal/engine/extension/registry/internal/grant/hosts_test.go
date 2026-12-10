package grant_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
)

func TestHosts(t *testing.T) {
	ask := grant.Ask{Capabilities: []grant.Capability{
		grant.Net("b.example"),
		grant.Net("a.example"),
		grant.Net("c.example"),
		grant.MCP,
	}}
	tests := []struct {
		name    string
		prepare func(grants *grant.Approvals) error
		want    []string
	}{
		{
			name:    "not registered",
			prepare: func(*grant.Approvals) error { return nil },
		},
		{
			name: "needs approval",
			prepare: func(grants *grant.Approvals) error {
				return grants.Register(context.Background(), gitID, ask)
			},
		},
		{
			name: "approved hosts sorted",
			prepare: func(grants *grant.Approvals) error {
				return grants.RegisterBundled(context.Background(), gitID, ask, grant.Decision{At: moment()})
			},
			want: []string{"a.example", "b.example", "c.example"},
		},
		{
			name: "revoked host dropped",
			prepare: func(grants *grant.Approvals) error {
				if err := grants.RegisterBundled(context.Background(), gitID, ask, grant.Decision{At: moment()}); err != nil {
					return err
				}
				return grants.Revoke(context.Background(), "git:net:b.example", grant.Decision{Client: clientA, At: later()})
			},
			want: []string{"a.example", "c.example"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			grants, _ := newGrants()
			require.NoError(t, tt.prepare(grants))

			hosts, err := grants.Hosts(context.Background(), gitID)

			require.NoError(t, err)
			require.Equal(t, tt.want, hosts)
		})
	}
}
