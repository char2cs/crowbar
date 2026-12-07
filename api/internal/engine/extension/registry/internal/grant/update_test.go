package grant_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
)

func TestUpdate(t *testing.T) {
	tests := []struct {
		name    string
		next    func(ask grant.Ask) grant.Ask
		verdict grant.Verdict
	}{
		{
			name: "same ask applies",
			next: func(ask grant.Ask) grant.Ask { return ask },

			verdict: grant.Applied,
		},
		{
			name: "dropping a grant applies",
			next: func(ask grant.Ask) grant.Ask {
				ask.Capabilities = ask.Capabilities[1:]
				return ask
			},
			verdict: grant.Applied,
		},
		{
			name: "new grant needs review",
			next: func(ask grant.Ask) grant.Ask {
				ask.Capabilities = append(ask.Capabilities, grant.Net("github.com"))
				return ask
			},
			verdict: grant.ReviewRequired,
		},
		{
			name: "new template needs review",
			next: func(ask grant.Ask) grant.Ask {
				ask.Templates = map[string]grant.Template{"git": ask.Templates["git"], "gh": {Program: "gh"}}
				return ask
			},
			verdict: grant.ReviewRequired,
		},
		{
			name: "changed program needs review",
			next: func(ask grant.Ask) grant.Ask {
				ask.Templates = map[string]grant.Template{"git": {Program: "git2", DenyArgs: []string{"--exec-path"}, Env: []string{"GIT_DIR"}}}
				return ask
			},
			verdict: grant.ReviewRequired,
		},
		{
			name: "changed deny-args needs review",
			next: func(ask grant.Ask) grant.Ask {
				ask.Templates = map[string]grant.Template{"git": {Program: "git", Env: []string{"GIT_DIR"}}}
				return ask
			},
			verdict: grant.ReviewRequired,
		},
		{
			name: "changed allow-config needs review",
			next: func(ask grant.Ask) grant.Ask {
				ask.Templates = map[string]grant.Template{"git": {Program: "git", DenyArgs: []string{"--exec-path"}, AllowConfig: []string{"a=b"}, Env: []string{"GIT_DIR"}}}
				return ask
			},
			verdict: grant.ReviewRequired,
		},
		{
			name: "changed env needs review",
			next: func(ask grant.Ask) grant.Ask {
				ask.Templates = map[string]grant.Template{"git": {Program: "git", DenyArgs: []string{"--exec-path"}, Env: []string{"HOME"}}}
				return ask
			},
			verdict: grant.ReviewRequired,
		},
		{
			name: "new tool needs review",
			next: func(ask grant.Ask) grant.Ask {
				ask.Tools = append(ask.Tools, grant.Tool{Name: "log"})
				return ask
			},
			verdict: grant.ReviewRequired,
		},
		{
			name: "changed tool description needs review",
			next: func(ask grant.Ask) grant.Ask {
				ask.Tools = []grant.Tool{{Name: "status", Description: "Other", Schema: "{}"}}
				return ask
			},
			verdict: grant.ReviewRequired,
		},
		{
			name: "changed tool schema needs review",
			next: func(ask grant.Ask) grant.Ask {
				ask.Tools = []grant.Tool{{Name: "status", Description: "Show status", Schema: "{1}"}}
				return ask
			},
			verdict: grant.ReviewRequired,
		},
		{
			name: "removed tool applies",
			next: func(ask grant.Ask) grant.Ask {
				ask.Tools = nil
				return ask
			},
			verdict: grant.Applied,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			grants, store := newGrants()
			require.NoError(t, grants.RegisterBundled(ctx, gitID, gitAsk(), grant.Decision{At: moment()}))
			require.NoError(t, grants.Revoke(ctx, "git:mcp", grant.Decision{Client: clientA, At: later()}))
			next := tt.next(gitAsk())

			verdict, err := grants.Update(ctx, gitID, next)

			require.NoError(t, err)
			require.Equal(t, tt.verdict, verdict)
			require.Equal(t, storedAsk(verdict, next), store.items[gitID].Ask)
		})
	}
}

func storedAsk(
	verdict grant.Verdict,
	next grant.Ask,
) grant.Ask {
	if verdict == grant.ReviewRequired {
		return gitAsk()
	}
	return next
}

func TestUpdateKeepsStates(t *testing.T) {
	ctx := context.Background()
	grants, _ := newGrants()
	require.NoError(t, registerBundled(grants))
	require.NoError(t, grants.Revoke(ctx, "git:mcp", grant.Decision{Client: clientA, At: later()}))
	next := gitAsk()
	next.Capabilities = next.Capabilities[:4]

	_, err := grants.Update(ctx, gitID, next)

	require.NoError(t, err)
	require.Equal(t, grant.Revoked, states(t, grants)[grant.MCP])
	require.Equal(t, grant.Approved, states(t, grants)[grant.AgentsStart])
}

func TestUpdateUnknownExtension(t *testing.T) {
	grants, _ := newGrants()

	_, err := grants.Update(context.Background(), gitID, gitAsk())

	require.ErrorIs(t, err, grant.ErrUnknown)
}

func TestAccept(t *testing.T) {
	tests := []struct {
		name      string
		register  func(grants *grant.Approvals) error
		wantState map[grant.Capability]grant.State
	}{
		{
			name: "bundled git update approves additions and keeps revoked",
			register: func(grants *grant.Approvals) error {
				return grants.RegisterBundled(context.Background(), gitID, gitAsk(), grant.Decision{At: moment()})
			},
			wantState: map[grant.Capability]grant.State{
				grant.Process("git"):    grant.Approved,
				grant.FSReadWrite:       grant.Approved,
				grant.AgentsStart:       grant.Approved,
				grant.MCP:               grant.Revoked,
				grant.Net("github.com"): grant.Approved,
			},
		},
		{
			name: "update of an extension left off keeps older grants waiting",
			register: func(grants *grant.Approvals) error {
				return grants.Register(context.Background(), gitID, gitAsk())
			},
			wantState: map[grant.Capability]grant.State{
				grant.Process("git"):    grant.NeedsApproval,
				grant.FSReadWrite:       grant.NeedsApproval,
				grant.AgentsStart:       grant.NeedsApproval,
				grant.MCP:               grant.Revoked,
				grant.Net("github.com"): grant.Approved,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			grants, store := newGrants()
			require.NoError(t, tt.register(grants))
			require.NoError(t, grants.Revoke(ctx, "git:mcp", grant.Decision{Client: clientA, At: later()}))
			next := gitAsk()
			next.Capabilities = append(next.Capabilities, grant.Net("github.com"))
			decision := grant.Decision{Client: clientB, At: later()}

			require.NoError(t, grants.Accept(ctx, gitID, next, decision))

			require.Equal(t, tt.wantState, states(t, grants))
			require.Equal(t, next, store.items[gitID].Ask)
			added := grantOf(t, grants, grant.Net("github.com"))
			require.Equal(t, grant.BasisReview, added.Basis)
			require.Equal(t, decision, added.Decision)
		})
	}
}

func TestAcceptDropsRemovedGrants(t *testing.T) {
	ctx := context.Background()
	grants, _ := newGrants()
	require.NoError(t, grants.Register(ctx, gitID, gitAsk()))
	next := gitAsk()
	next.Capabilities = []grant.Capability{grant.MCP}

	require.NoError(t, grants.Accept(ctx, gitID, next, grant.Decision{}))

	require.Equal(t, map[grant.Capability]grant.State{grant.MCP: grant.NeedsApproval}, states(t, grants))
}

func TestAcceptUnknownExtension(t *testing.T) {
	grants, _ := newGrants()

	err := grants.Accept(context.Background(), gitID, gitAsk(), grant.Decision{})

	require.ErrorIs(t, err, grant.ErrUnknown)
}
