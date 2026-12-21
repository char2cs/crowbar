package grant_test

import (
	"context"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
)

const (
	gitID       = extension.ID("git")
	workflowsID = extension.ID("workflows")
	clientA     = "client-a"
	clientB     = "client-b"
)

func moment() time.Time {
	return time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC)
}

func later() time.Time {
	return moment().Add(time.Hour)
}

type memory struct {
	items map[extension.ID]grant.Book
}

func newMemory() *memory {
	return &memory{items: map[extension.ID]grant.Book{}}
}

func (m *memory) FindByKey(
	_ context.Context,
	id extension.ID,
) (
	*grant.Book,
	error,
) {
	item, ok := m.items[id]
	if !ok {
		return nil, nil
	}
	item.Grants = slices.Clone(item.Grants)
	return &item, nil
}

func (m *memory) Atomically(
	_ context.Context,
	fn func(tx store.Tx[grant.Book, extension.ID]) error,
) error {
	snapshot := maps.Clone(m.items)
	if err := fn(memoryTx{memory: m}); err != nil {
		m.items = snapshot
		return err
	}
	return nil
}

type memoryTx struct {
	memory *memory
}

func (t memoryTx) FindByKey(
	ctx context.Context,
	id extension.ID,
) (
	*grant.Book,
	error,
) {
	return t.memory.FindByKey(ctx, id)
}

func (t memoryTx) Save(
	_ context.Context,
	item grant.Book,
) error {
	t.memory.items[item.Extension] = item
	return nil
}

func (t memoryTx) Delete(
	_ context.Context,
	id extension.ID,
) error {
	delete(t.memory.items, id)
	return nil
}

func (t memoryTx) FindAll(
	_ context.Context,
) (
	[]grant.Book,
	error,
) {
	return slices.Collect(maps.Values(t.memory.items)), nil
}

func (t memoryTx) Native() any {
	return nil
}

func newGrants() (
	grant.Approvals,
	*memory,
) {
	stored := newMemory()
	return grant.New(stored, stored), stored
}

func gitAsk() grant.Ask {
	return grant.Ask{
		Capabilities: []grant.Capability{
			grant.Process("git"),
			grant.FSReadWrite,
			grant.AgentsStart,
			grant.MCP,
		},
		Templates: map[string]grant.Template{
			"git": {Program: "git", DenyArgs: []string{"--exec-path"}, Env: []string{"GIT_DIR"}},
		},
		Tools: []grant.Tool{{Name: "status", Description: "Show status", Schema: "{}"}},
	}
}

func states(
	t *testing.T,
	grants grant.Approvals,
) (
	result map[grant.Capability]grant.State,
) {
	t.Helper()
	listed, err := grants.Checking.List(context.Background(), gitID)
	require.NoError(t, err)
	result = map[grant.Capability]grant.State{}
	for _, item := range listed {
		result[item.Capability] = item.State
	}
	return result
}

func grantOf(
	t *testing.T,
	grants grant.Approvals,
	capability grant.Capability,
) (
	found grant.Grant,
) {
	t.Helper()
	listed, err := grants.Checking.List(context.Background(), gitID)
	require.NoError(t, err)
	index := slices.IndexFunc(listed, func(item grant.Grant) bool {
		return item.Capability == capability
	})
	require.GreaterOrEqual(t, index, 0)
	return listed[index]
}

func TestRegister(t *testing.T) {
	grants, _ := newGrants()
	ask := gitAsk()
	ask.Capabilities = append(ask.Capabilities, grant.Process("git"), grant.Use("crowbar:forge/hosting"))

	require.NoError(t, grants.Registering.Register(context.Background(), gitID, ask))

	require.Equal(t, map[grant.Capability]grant.State{
		grant.Process("git"):               grant.NeedsApproval,
		grant.FSReadWrite:                  grant.NeedsApproval,
		grant.AgentsStart:                  grant.NeedsApproval,
		grant.MCP:                          grant.NeedsApproval,
		grant.Use("crowbar:forge/hosting"): grant.NeedsApproval,
	}, states(t, grants))
}

func TestRegisterBundled(t *testing.T) {
	grants, _ := newGrants()
	decision := grant.Decision{At: moment()}

	require.NoError(t, grants.Registering.RegisterBundled(context.Background(), gitID, gitAsk(), decision))

	for _, capability := range gitAsk().Capabilities {
		item := grantOf(t, grants, capability)
		require.Equal(t, grant.Approved, item.State)
		require.Equal(t, grant.BasisInstall, item.Basis)
		require.Equal(t, decision, item.Decision)
	}
}

func TestRemove(t *testing.T) {
	grants, stored := newGrants()
	require.NoError(t, grants.Registering.Register(context.Background(), gitID, gitAsk()))
	require.NoError(t, grants.Registering.Register(context.Background(), workflowsID, gitAsk()))

	require.NoError(t, grants.Registering.Remove(context.Background(), gitID))

	require.NotContains(t, stored.items, gitID)
	require.Contains(t, stored.items, workflowsID)
}

func TestOwner(t *testing.T) {
	grants, _ := newGrants()

	owner, err := grants.Deciding.Owner("git:process:git")
	require.NoError(t, err)
	require.Equal(t, gitID, owner)

	_, err = grants.Deciding.Owner("nothing")
	require.ErrorIs(t, err, grant.ErrUnknown)
}

func TestList(t *testing.T) {
	grants, _ := newGrants()

	none, err := grants.Checking.List(context.Background(), gitID)
	require.NoError(t, err)
	require.Empty(t, none)

	require.NoError(t, grants.Registering.Register(context.Background(), gitID, gitAsk()))
	listed, err := grants.Checking.List(context.Background(), gitID)
	require.NoError(t, err)
	require.Len(t, listed, 4)
}

func TestApproveAndRevoke(t *testing.T) {
	ctx := context.Background()
	grants, _ := newGrants()
	require.NoError(t, grants.Registering.Register(ctx, gitID, gitAsk()))
	approve := grant.Decision{Client: clientA, At: moment()}
	revoke := grant.Decision{Client: clientB, At: later()}

	require.NoError(t, grants.Deciding.Approve(ctx, "git:process:git", approve))
	require.NoError(t, grants.Checking.Check(ctx, gitID, grant.Process("git")))

	require.NoError(t, grants.Deciding.Revoke(ctx, "git:process:git", revoke))
	require.Error(t, grants.Checking.Check(ctx, gitID, grant.Process("git")))

	require.NoError(t, grants.Deciding.Approve(ctx, "git:process:git", approve))
	require.NoError(t, grants.Checking.Check(ctx, gitID, grant.Process("git")))

	item := grantOf(t, grants, grant.Process("git"))
	require.Equal(t, grant.BasisApprove, item.Basis)
	require.Equal(t, approve, item.Decision)
}

func TestRevokeRecordsClientAndTime(t *testing.T) {
	ctx := context.Background()
	grants, _ := newGrants()
	require.NoError(t, grants.Registering.RegisterBundled(ctx, gitID, gitAsk(), grant.Decision{At: moment()}))
	revoke := grant.Decision{Client: clientB, At: later()}

	require.NoError(t, grants.Deciding.Revoke(ctx, "git:mcp", revoke))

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
			grants, stored := newGrants()
			require.NoError(t, grants.Registering.Register(ctx, gitID, gitAsk()))
			before := len(stored.items[gitID].Grants)

			require.ErrorIs(t, grants.Deciding.Approve(ctx, tt.id, grant.Decision{}), grant.ErrUnknown)
			require.ErrorIs(t, grants.Deciding.Revoke(ctx, tt.id, grant.Decision{}), grant.ErrUnknown)
			require.Len(t, stored.items[gitID].Grants, before)
		})
	}
}

func registerBundled(grants grant.Approvals) error {
	return grants.Registering.RegisterBundled(context.Background(), gitID, gitAsk(), grant.Decision{At: moment()})
}

func registerThenRevoke(grants grant.Approvals) error {
	if err := registerBundled(grants); err != nil {
		return err
	}
	return grants.Deciding.Revoke(context.Background(), "git:fs:read-write", grant.Decision{Client: clientA, At: later()})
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

	require.NoError(t, grants.Checking.Check(context.Background(), gitID, grant.Process("git")))
}

func TestCheckDenied(t *testing.T) {
	tests := []struct {
		name       string
		capability grant.Capability
		prepare    func(grants grant.Approvals) error
		denial     verdict.Denial
	}{
		{
			name:       "not yet approved",
			capability: grant.Process("git"),
			prepare: func(grants grant.Approvals) error {
				return grants.Registering.Register(context.Background(), gitID, gitAsk())
			},
			denial: verdict.RequireApproval("process:git"),
		},
		{
			name:       "revoked reads as needing approval",
			capability: grant.FSReadWrite,
			prepare:    registerThenRevoke,
			denial:     verdict.RequireApproval("fs:read-write"),
		},
		{
			name:       "not in the manifest",
			capability: grant.Net("example.com"),
			prepare:    registerBundled,
			denial:     verdict.Refuse("not in manifest"),
		},
		{
			name:       "extension not registered",
			capability: grant.MCP,
			prepare:    func(grant.Approvals) error { return nil },
			denial:     verdict.Refuse("not in manifest"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			grants, _ := newGrants()
			require.NoError(t, tt.prepare(grants))

			assertDenial(t, grants.Checking.Check(context.Background(), gitID, tt.capability), tt.denial)
		})
	}
}

func TestCheckLeavesStateUntouched(t *testing.T) {
	grants, stored := newGrants()
	require.NoError(t, grants.Registering.Register(context.Background(), gitID, gitAsk()))
	before := maps.Clone(stored.items)

	require.Error(t, grants.Checking.Check(context.Background(), gitID, grant.MCP))

	require.Equal(t, before, stored.items)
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
		prepare func(grants grant.Approvals) error
		want    []string
	}{
		{
			name:    "not registered",
			prepare: func(grant.Approvals) error { return nil },
		},
		{
			name: "needs approval",
			prepare: func(grants grant.Approvals) error {
				return grants.Registering.Register(context.Background(), gitID, ask)
			},
		},
		{
			name: "approved hosts sorted",
			prepare: func(grants grant.Approvals) error {
				return grants.Registering.RegisterBundled(context.Background(), gitID, ask, grant.Decision{At: moment()})
			},
			want: []string{"a.example", "b.example", "c.example"},
		},
		{
			name: "revoked host dropped",
			prepare: func(grants grant.Approvals) error {
				if err := grants.Registering.RegisterBundled(context.Background(), gitID, ask, grant.Decision{At: moment()}); err != nil {
					return err
				}
				return grants.Deciding.Revoke(context.Background(), "git:net:b.example", grant.Decision{Client: clientA, At: later()})
			},
			want: []string{"a.example", "c.example"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			grants, _ := newGrants()
			require.NoError(t, tt.prepare(grants))

			hosts, err := grants.Checking.Hosts(context.Background(), gitID)

			require.NoError(t, err)
			require.Equal(t, tt.want, hosts)
		})
	}
}

func revokeAll(
	t *testing.T,
	grants grant.Approvals,
	ids []string,
) {
	t.Helper()
	for _, id := range ids {
		require.NoError(t, grants.Deciding.Revoke(context.Background(), id, grant.Decision{Client: clientA, At: moment()}))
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
			require.NoError(t, grants.Registering.Register(context.Background(), gitID, ask))
			revokeAll(t, grants, tt.revoke)

			err := grants.Updating.TurnOn(context.Background(), grant.Turn{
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
	require.NoError(t, grants.Registering.Register(context.Background(), gitID, gitAsk()))

	require.NoError(t, grants.Updating.TurnOn(context.Background(), grant.Turn{
		Extension: gitID,
		Decision:  grant.Decision{Client: clientB, At: later()},
	}))

	item := grantOf(t, grants, grant.MCP)
	require.Equal(t, grant.BasisTurnOn, item.Basis)
	require.Equal(t, grant.Decision{Client: clientB, At: later()}, item.Decision)
}

func TestTurnOnUnknownExtension(t *testing.T) {
	grants, _ := newGrants()

	err := grants.Updating.TurnOn(context.Background(), grant.Turn{Extension: gitID})

	require.ErrorIs(t, err, grant.ErrUnknown)
}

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
			grants, stored := newGrants()
			require.NoError(t, grants.Registering.RegisterBundled(ctx, gitID, gitAsk(), grant.Decision{At: moment()}))
			require.NoError(t, grants.Deciding.Revoke(ctx, "git:mcp", grant.Decision{Client: clientA, At: later()}))
			next := tt.next(gitAsk())

			outcome, err := grants.Updating.Update(ctx, gitID, next)

			require.NoError(t, err)
			require.Equal(t, tt.verdict, outcome)
			require.Equal(t, storedAsk(outcome, next), stored.items[gitID].Ask)
		})
	}
}

func storedAsk(
	outcome grant.Verdict,
	next grant.Ask,
) grant.Ask {
	if outcome == grant.ReviewRequired {
		return gitAsk()
	}
	return next
}

func TestUpdateKeepsStates(t *testing.T) {
	ctx := context.Background()
	grants, _ := newGrants()
	require.NoError(t, registerBundled(grants))
	require.NoError(t, grants.Deciding.Revoke(ctx, "git:mcp", grant.Decision{Client: clientA, At: later()}))
	next := gitAsk()
	next.Capabilities = next.Capabilities[:4]

	_, err := grants.Updating.Update(ctx, gitID, next)

	require.NoError(t, err)
	require.Equal(t, grant.Revoked, states(t, grants)[grant.MCP])
	require.Equal(t, grant.Approved, states(t, grants)[grant.AgentsStart])
}

func TestUpdateUnknownExtension(t *testing.T) {
	grants, _ := newGrants()

	_, err := grants.Updating.Update(context.Background(), gitID, gitAsk())

	require.ErrorIs(t, err, grant.ErrUnknown)
}

func TestAccept(t *testing.T) {
	tests := []struct {
		name      string
		register  func(grants grant.Approvals) error
		wantState map[grant.Capability]grant.State
	}{
		{
			name: "bundled git update approves additions and keeps revoked",
			register: func(grants grant.Approvals) error {
				return grants.Registering.RegisterBundled(context.Background(), gitID, gitAsk(), grant.Decision{At: moment()})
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
			register: func(grants grant.Approvals) error {
				return grants.Registering.Register(context.Background(), gitID, gitAsk())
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
			grants, stored := newGrants()
			require.NoError(t, tt.register(grants))
			require.NoError(t, grants.Deciding.Revoke(ctx, "git:mcp", grant.Decision{Client: clientA, At: later()}))
			next := gitAsk()
			next.Capabilities = append(next.Capabilities, grant.Net("github.com"))
			decision := grant.Decision{Client: clientB, At: later()}

			require.NoError(t, grants.Updating.Accept(ctx, gitID, next, decision))

			require.Equal(t, tt.wantState, states(t, grants))
			require.Equal(t, next, stored.items[gitID].Ask)
			added := grantOf(t, grants, grant.Net("github.com"))
			require.Equal(t, grant.BasisReview, added.Basis)
			require.Equal(t, decision, added.Decision)
		})
	}
}

func TestAcceptDropsRemovedGrants(t *testing.T) {
	ctx := context.Background()
	grants, _ := newGrants()
	require.NoError(t, grants.Registering.Register(ctx, gitID, gitAsk()))
	next := gitAsk()
	next.Capabilities = []grant.Capability{grant.MCP}

	require.NoError(t, grants.Updating.Accept(ctx, gitID, next, grant.Decision{}))

	require.Equal(t, map[grant.Capability]grant.State{grant.MCP: grant.NeedsApproval}, states(t, grants))
}

func TestAcceptUnknownExtension(t *testing.T) {
	grants, _ := newGrants()

	err := grants.Updating.Accept(context.Background(), gitID, gitAsk(), grant.Decision{})

	require.ErrorIs(t, err, grant.ErrUnknown)
}
