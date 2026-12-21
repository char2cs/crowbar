package grant_test

import (
	"context"
	"maps"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
)

func TestApproveAndRevoke(t *testing.T) {
	ctx := context.Background()
	grants, _ := newGrants()
	require.NoError(t, grants.Register(ctx, gitID, gitAsk()))
	approve := grant.Decision{Client: clientA, At: moment()}
	revoke := grant.Decision{Client: clientB, At: later()}

	require.NoError(t, grants.Approve(ctx, "git:process:git", approve))
	require.NoError(t, grants.Check(ctx, gitID, grant.Process("git")))

	require.NoError(t, grants.Revoke(ctx, "git:process:git", revoke))
	require.Error(t, grants.Check(ctx, gitID, grant.Process("git")))

	require.NoError(t, grants.Approve(ctx, "git:process:git", approve))
	require.NoError(t, grants.Check(ctx, gitID, grant.Process("git")))

	item := grantOf(t, grants, grant.Process("git"))
	require.Equal(t, grant.BasisApprove, item.Basis)
	require.Equal(t, approve, item.Decision)
}

func TestRevokeRecordsClientAndTime(t *testing.T) {
	ctx := context.Background()
	grants, _ := newGrants()
	require.NoError(t, grants.RegisterBundled(ctx, gitID, gitAsk(), grant.Decision{At: moment()}))
	revoke := grant.Decision{Client: clientB, At: later()}

	require.NoError(t, grants.Revoke(ctx, "git:mcp", revoke))

	item := grantOf(t, grants, grant.MCP)
	require.Equal(t, grant.Revoked, item.State)
	require.Equal(t, revoke, item.Decision)
}

func TestDecideRefusals(t *testing.T) {
	tests := []struct {
		name string
		id   string
	}{
		{name: "malformed id", id: "nothing"},
		{name: "empty capability", id: "git:"},
		{name: "invalid extension id", id: "Git!:mcp"},
		{name: "unknown extension", id: "other:mcp"},
		{name: "capability not listed", id: "git:net:example.com"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			grants, store := newGrants()
			require.NoError(t, grants.Register(ctx, gitID, gitAsk()))
			before := len(store.items[gitID].Grants)

			require.ErrorIs(t, grants.Approve(ctx, tt.id, grant.Decision{}), grant.ErrUnknown)
			require.ErrorIs(t, grants.Revoke(ctx, tt.id, grant.Decision{}), grant.ErrUnknown)
			require.Len(t, store.items[gitID].Grants, before)
		})
	}
}

func registerBundled(grants *grant.Approvals) error {
	return grants.RegisterBundled(context.Background(), gitID, gitAsk(), grant.Decision{At: moment()})
}

func registerThenRevoke(grants *grant.Approvals) error {
	if err := registerBundled(grants); err != nil {
		return err
	}
	return grants.Revoke(context.Background(), "git:fs:read-write", grant.Decision{Client: clientA, At: later()})
}

func assertDenial(
	t *testing.T,
	err error,
	denial verdict.Denial,
) {
	t.Helper()
	require.ErrorIs(t, err, verdict.ErrDenied)
	var denied verdict.Denied
	require.ErrorAs(t, err, &denied)
	require.Equal(t, denial, denied.Denial)
}

func TestCheckApproved(t *testing.T) {
	grants, _ := newGrants()
	require.NoError(t, registerBundled(grants))

	require.NoError(t, grants.Check(context.Background(), gitID, grant.Process("git")))
}

func TestCheckDenied(t *testing.T) {
	tests := []struct {
		name       string
		capability grant.Capability
		prepare    func(grants *grant.Approvals) error
		denial     verdict.Denial
	}{
		{
			name:       "not yet approved",
			capability: grant.Process("git"),
			prepare: func(grants *grant.Approvals) error {
				return grants.Register(context.Background(), gitID, gitAsk())
			},
			denial: verdict.NeedsApproval{Grant: "process:git"},
		},
		{
			name:       "revoked reads as needing approval",
			capability: grant.FSReadWrite,
			prepare:    registerThenRevoke,
			denial:     verdict.NeedsApproval{Grant: "fs:read-write"},
		},
		{
			name:       "not in the manifest",
			capability: grant.Net("example.com"),
			prepare:    registerBundled,
			denial:     verdict.Refused{Reason: "not in manifest"},
		},
		{
			name:       "extension not registered",
			capability: grant.MCP,
			prepare:    func(*grant.Approvals) error { return nil },
			denial:     verdict.Refused{Reason: "not in manifest"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			grants, _ := newGrants()
			require.NoError(t, tt.prepare(grants))

			assertDenial(t, grants.Check(context.Background(), gitID, tt.capability), tt.denial)
		})
	}
}

func TestCheckLeavesStateUntouched(t *testing.T) {
	grants, store := newGrants()
	require.NoError(t, grants.Register(context.Background(), gitID, gitAsk()))
	before := maps.Clone(store.items)

	require.Error(t, grants.Check(context.Background(), gitID, grant.MCP))

	require.Equal(t, before, store.items)
}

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

func revokeAll(
	t *testing.T,
	grants *grant.Approvals,
	ids []string,
) {
	t.Helper()
	for _, id := range ids {
		require.NoError(t, grants.Revoke(context.Background(), id, grant.Decision{Client: clientA, At: moment()}))
	}
}

func TestTurnOn(t *testing.T) {
	forge := grant.Use("crowbar:forge/hosting")
	tests := []struct {
		name      string
		revoke    []string
		providers []string
		want      map[grant.Capability]grant.State
	}{
		{
			name: "approves every listed grant",
			want: map[grant.Capability]grant.State{
				grant.Process("git"): grant.Approved,
				grant.MCP:            grant.Approved,
				forge:                grant.NeedsApproval,
			},
		},
		{
			name:      "approves a use grant whose provider is installed",
			providers: []string{"crowbar:forge/hosting"},
			want: map[grant.Capability]grant.State{
				grant.Process("git"): grant.Approved,
				grant.MCP:            grant.Approved,
				forge:                grant.Approved,
			},
		},
		{
			name:   "a revoked grant stays revoked",
			revoke: []string{"git:mcp"},
			want: map[grant.Capability]grant.State{
				grant.Process("git"): grant.Approved,
				grant.MCP:            grant.Revoked,
				forge:                grant.NeedsApproval,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			grants, _ := newGrants()
			ask := grant.Ask{Capabilities: []grant.Capability{grant.Process("git"), grant.MCP, forge}}
			require.NoError(t, grants.Register(context.Background(), gitID, ask))
			revokeAll(t, grants, tt.revoke)

			err := grants.TurnOn(context.Background(), grant.Turn{
				Extension: gitID,
				Decision:  grant.Decision{Client: clientB, At: later()},
				Providers: tt.providers,
			})

			require.NoError(t, err)
			require.Equal(t, tt.want, states(t, grants))
		})
	}
}

func TestTurnOnRecordsClientAndTime(t *testing.T) {
	grants, _ := newGrants()
	require.NoError(t, grants.Register(context.Background(), gitID, gitAsk()))

	require.NoError(t, grants.TurnOn(context.Background(), grant.Turn{
		Extension: gitID,
		Decision:  grant.Decision{Client: clientB, At: later()},
	}))

	item := grantOf(t, grants, grant.MCP)
	require.Equal(t, grant.BasisTurnOn, item.Basis)
	require.Equal(t, grant.Decision{Client: clientB, At: later()}, item.Decision)
}

func TestTurnOnUnknownExtension(t *testing.T) {
	grants, _ := newGrants()

	err := grants.TurnOn(context.Background(), grant.Turn{Extension: gitID})

	require.ErrorIs(t, err, grant.ErrUnknown)
}
