package grant_test

import (
	"context"
	"errors"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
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
	items    map[extension.ID]grant.Book
	facts    []event.Fact
	natives  []any
	saveFail error
	emitFail error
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
	if t.memory.saveFail != nil {
		return t.memory.saveFail
	}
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
	return t.memory
}

func (m *memory) Emit(
	_ context.Context,
	tx any,
	fact event.Fact,
) error {
	if m.emitFail != nil {
		return m.emitFail
	}
	m.natives = append(m.natives, tx)
	m.facts = append(m.facts, fact)
	return nil
}

func newGrants() (
	grant.Approvals,
	*memory,
) {
	stored := newMemory()
	return grant.New(stored, stored, stored), stored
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
	listed, err := grants.List(context.Background(), gitID)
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
	listed, err := grants.List(context.Background(), gitID)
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

	require.NoError(t, grants.Register(context.Background(), gitID, ask))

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

	require.NoError(t, grants.RegisterBundled(context.Background(), gitID, gitAsk(), decision))

	for _, capability := range gitAsk().Capabilities {
		item := grantOf(t, grants, capability)
		require.Equal(t, grant.Approved, item.State)
		require.Equal(t, grant.BasisInstall, item.Basis)
		require.Equal(t, decision, item.Decision)
	}
}

func TestRemove(t *testing.T) {
	grants, stored := newGrants()
	require.NoError(t, grants.Register(context.Background(), gitID, gitAsk()))
	require.NoError(t, grants.Register(context.Background(), workflowsID, gitAsk()))

	require.NoError(t, grants.Remove(context.Background(), gitID))

	require.NotContains(t, stored.items, gitID)
	require.Contains(t, stored.items, workflowsID)
}

func TestPending(t *testing.T) {
	grants, _ := newGrants()

	_, err := grants.Pending(context.Background(), gitID, gitAsk())
	require.ErrorIs(t, err, grant.ErrUnknown)

	require.NoError(t, grants.Register(context.Background(), gitID, gitAsk()))
	same, err := grants.Pending(context.Background(), gitID, gitAsk())
	require.NoError(t, err)
	require.True(t, same.Empty())

	wider := gitAsk()
	wider.Capabilities = append(wider.Capabilities, grant.Net("new.example"))
	more, err := grants.Pending(context.Background(), gitID, wider)
	require.NoError(t, err)
	require.Equal(t, []grant.Capability{grant.Net("new.example")}, more.Grants)
}

func TestPendingShowsEachWideGrant(t *testing.T) {
	tests := []struct {
		name  string
		added grant.Capability
	}{
		{name: "any program", added: grant.ProcessAny},
		{name: "any address", added: grant.NetAny},
		{name: "agents in the background", added: grant.AgentsBackground},
		{name: "reading threads", added: grant.ThreadsRead},
		{name: "web return", added: grant.WebReturn},
		{name: "any use", added: grant.UseAny},
		{name: "instructions", added: grant.Instructions},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			grants, _ := newGrants()
			require.NoError(t, grants.Register(context.Background(), gitID, gitAsk()))
			wider := gitAsk()
			wider.Capabilities = append(wider.Capabilities, tt.added)

			pending, err := grants.Pending(context.Background(), gitID, wider)

			require.NoError(t, err)
			require.Equal(t, []grant.Capability{tt.added}, pending.Grants)
		})
	}
}

func TestOwner(t *testing.T) {
	owner, _, err := grant.ParseID("git:process:git")
	require.NoError(t, err)
	require.Equal(t, gitID, owner)

	_, _, err = grant.ParseID("nothing")
	require.ErrorIs(t, err, grant.ErrUnknown)
}

func TestList(t *testing.T) {
	grants, _ := newGrants()

	none, err := grants.List(context.Background(), gitID)
	require.NoError(t, err)
	require.Empty(t, none)

	require.NoError(t, grants.Register(context.Background(), gitID, gitAsk()))
	listed, err := grants.List(context.Background(), gitID)
	require.NoError(t, err)
	require.Len(t, listed, 4)
}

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
			grants, stored := newGrants()
			require.NoError(t, grants.Register(ctx, gitID, gitAsk()))
			before := len(stored.items[gitID].Grants)

			require.ErrorIs(t, grants.Approve(ctx, tt.id, grant.Decision{}), grant.ErrUnknown)
			require.ErrorIs(t, grants.Revoke(ctx, tt.id, grant.Decision{}), grant.ErrUnknown)
			require.Len(t, stored.items[gitID].Grants, before)
		})
	}
}

func registerBundled(grants grant.Approvals) error {
	return grants.RegisterBundled(context.Background(), gitID, gitAsk(), grant.Decision{At: moment()})
}

func registerThenRevoke(grants grant.Approvals) error {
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
		prepare    func(grants grant.Approvals) error
		denial     verdict.Denial
	}{
		{
			name:       "not yet approved",
			capability: grant.Process("git"),
			prepare: func(grants grant.Approvals) error {
				return grants.Register(context.Background(), gitID, gitAsk())
			},
			denial: verdict.RequireApproval("git", "process:git"),
		},
		{
			name:       "revoked reads as needing approval",
			capability: grant.FSReadWrite,
			prepare:    registerThenRevoke,
			denial:     verdict.RequireApproval("git", "fs:read-write"),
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

			assertDenial(t, grants.Check(context.Background(), gitID, tt.capability), tt.denial)
		})
	}
}

func TestCheckLeavesStateUntouched(t *testing.T) {
	grants, stored := newGrants()
	require.NoError(t, grants.Register(context.Background(), gitID, gitAsk()))
	before := maps.Clone(stored.items)

	require.Error(t, grants.Check(context.Background(), gitID, grant.MCP))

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
				return grants.Register(context.Background(), gitID, ask)
			},
		},
		{
			name: "approved hosts sorted",
			prepare: func(grants grant.Approvals) error {
				return grants.RegisterBundled(context.Background(), gitID, ask, grant.Decision{At: moment()})
			},
			want: []string{"a.example", "b.example", "c.example"},
		},
		{
			name: "the any grant is every host",
			prepare: func(grants grant.Approvals) error {
				wide := grant.Ask{Capabilities: []grant.Capability{grant.NetAny}}
				return grants.RegisterBundled(context.Background(), gitID, wide, grant.Decision{At: moment()})
			},
			want: []string{"*"},
		},
		{
			name: "revoked host dropped",
			prepare: func(grants grant.Approvals) error {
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
	grants grant.Approvals,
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
		reviewed  string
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
		{
			name:     "what was reviewed is approved whole, what was revoked once too",
			revoke:   []string{"git:mcp"},
			reviewed: "abc",
			want: map[grant.Capability]grant.State{
				grant.Process("git"): grant.Approved,
				grant.MCP:            grant.Approved,
				forge:                grant.Approved,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			grants, _ := newGrants()
			ask := grant.Ask{Capabilities: []grant.Capability{grant.Process("git"), grant.MCP, forge}}
			require.NoError(t, grants.Register(context.Background(), gitID, ask))
			revokeAll(t, grants, tt.revoke)

			_, err := grants.TurnOn(context.Background(), nil, grant.Turn{
				Extension: gitID,
				Decision:  grant.Decision{Client: clientB, At: later(), Reviewed: tt.reviewed},
				Providers: tt.providers,
			})

			require.NoError(t, err)
			require.Equal(t, tt.want, states(t, grants))
		})
	}
}

func TestTurnOnApprovesAnyUseWithoutAProvider(t *testing.T) {
	grants, _ := newGrants()
	require.NoError(t, grants.Register(context.Background(), gitID, grant.Ask{Capabilities: []grant.Capability{grant.UseAny}}))

	_, err := grants.TurnOn(context.Background(), nil, grant.Turn{Extension: gitID})
	require.NoError(t, err)

	require.Equal(t, map[grant.Capability]grant.State{grant.UseAny: grant.Approved}, states(t, grants))
}

func TestTurnOnRecordsClientAndTime(t *testing.T) {
	grants, _ := newGrants()
	require.NoError(t, grants.Register(context.Background(), gitID, gitAsk()))

	_, turned := grants.TurnOn(context.Background(), nil, grant.Turn{
		Extension: gitID,
		Decision:  grant.Decision{Client: clientB, At: later()},
	})
	require.NoError(t, turned)

	item := grantOf(t, grants, grant.MCP)
	require.Equal(t, grant.BasisTurnOn, item.Basis)
	require.Equal(t, grant.Decision{Client: clientB, At: later()}, item.Decision)
}

func TestTurnOnUnknownExtension(t *testing.T) {
	grants, _ := newGrants()

	_, err := grants.TurnOn(context.Background(), nil, grant.Turn{Extension: gitID})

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
			require.NoError(t, grants.RegisterBundled(ctx, gitID, gitAsk(), grant.Decision{At: moment()}))
			require.NoError(t, grants.Revoke(ctx, "git:mcp", grant.Decision{Client: clientA, At: later()}))
			next := tt.next(gitAsk())

			outcome, err := grants.Update(ctx, gitID, next)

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
		register  func(grants grant.Approvals) error
		wantState map[grant.Capability]grant.State
	}{
		{
			name: "bundled git update approves additions and keeps revoked",
			register: func(grants grant.Approvals) error {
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
			register: func(grants grant.Approvals) error {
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
			grants, stored := newGrants()
			require.NoError(t, tt.register(grants))
			require.NoError(t, grants.Revoke(ctx, "git:mcp", grant.Decision{Client: clientA, At: later()}))
			next := gitAsk()
			next.Capabilities = append(next.Capabilities, grant.Net("github.com"))
			decision := grant.Decision{Client: clientB, At: later()}

			require.NoError(t, grants.Accept(ctx, gitID, next, decision))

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
	require.NoError(t, grants.Register(ctx, gitID, gitAsk()))
	next := gitAsk()
	next.Capabilities = []grant.Capability{grant.MCP}

	require.NoError(t, grants.Accept(ctx, gitID, next, grant.Decision{}))

	require.Equal(t, map[grant.Capability]grant.State{grant.MCP: grant.NeedsApproval}, states(t, grants))
}

func registerInstalled(
	grants grant.Approvals,
	ask grant.Ask,
) error {
	return grants.Register(context.Background(), gitID, ask)
}

func registerAsBundled(
	grants grant.Approvals,
	ask grant.Ask,
) error {
	return grants.RegisterBundled(context.Background(), gitID, ask, grant.Decision{})
}

func acceptEach(
	ctx context.Context,
	t *testing.T,
	grants grant.Approvals,
	asks []grant.Ask,
) {
	t.Helper()
	for _, next := range asks {
		require.NoError(t, grants.Accept(ctx, gitID, next, grant.Decision{}))
	}
}

func TestNeverAskedSecretsOutlivesEveryVersionThatAsked(
	t *testing.T,
) {
	ctx := context.Background()
	plain := gitAsk()
	plain.Capabilities = []grant.Capability{grant.MCP}
	secretive := gitAsk()
	secretive.Capabilities = []grant.Capability{grant.Secret}
	tests := []struct {
		name string
		asks []grant.Ask
		want bool
	}{
		{"never asked", []grant.Ask{plain, plain}, true},
		{"the first version asked", []grant.Ask{secretive, plain}, false},
		{"a later version asked", []grant.Ask{plain, secretive, plain}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			grants, stored := newGrants()
			require.NoError(t, grants.Register(ctx, gitID, tc.asks[0]))
			acceptEach(ctx, t, grants, tc.asks[1:])

			never, err := grant.NeverAskedSecrets(ctx, stored, gitID)

			require.NoError(t, err)
			require.Equal(t, tc.want, never)
		})
	}
}

func TestASecondInstallOverAKeptBookNeverClaimsSecretsWereNeverAsked(
	t *testing.T,
) {
	ctx := context.Background()
	plain := gitAsk()
	plain.Capabilities = []grant.Capability{grant.MCP}
	secretive := gitAsk()
	secretive.Capabilities = []grant.Capability{grant.Secret}
	registers := map[string]func(grant.Approvals, grant.Ask) error{"installed": registerInstalled, "bundled": registerAsBundled}
	for name, register := range registers {
		t.Run(name, func(t *testing.T) {
			grants, stored := newGrants()
			require.NoError(t, register(grants, secretive))
			require.NoError(t, register(grants, plain))

			never, err := grant.NeverAskedSecrets(ctx, stored, gitID)

			require.NoError(t, err)
			require.False(t, never)
		})
	}
}

func TestNeverAskedSecretsIsNotClaimedWithoutARecord(
	t *testing.T,
) {
	_, stored := newGrants()
	never, err := grant.NeverAskedSecrets(context.Background(), stored, gitID)
	require.NoError(t, err)
	require.False(t, never)

	stored.items[gitID] = grant.Book{Extension: gitID}
	never, err = grant.NeverAskedSecrets(context.Background(), stored, gitID)
	require.NoError(t, err)
	require.False(t, never)
}

func TestAcceptUnknownExtension(t *testing.T) {
	grants, _ := newGrants()

	err := grants.Accept(context.Background(), gitID, gitAsk(), grant.Decision{})

	require.ErrorIs(t, err, grant.ErrUnknown)
}

type announced struct {
	name    event.Name
	target  string
	payload string
}

func announcements(
	stored *memory,
) (
	held []announced,
) {
	for _, fact := range stored.facts {
		held = append(held, announced{name: fact.Name, target: fact.Target, payload: string(fact.Payload)})
	}
	return held
}

func TestGrantChangesAreAnnounced(t *testing.T) {
	ctx := context.Background()
	changed := announced{name: event.ExtensionChanged, target: "git", payload: `{"id":"git"}`}
	granted := announced{name: event.PermissionGranted, target: "git", payload: `{"extension":"git","grant":"process:git"}`}
	decision := grant.Decision{Client: clientA, At: moment()}
	tests := []struct {
		name string
		run  func(grants grant.Approvals) error
		want []announced
	}{
		{name: "approve", run: func(g grant.Approvals) error {
			return g.Approve(ctx, "git:process:git", decision)
		}, want: []announced{granted, changed}},
		{name: "revoke", run: func(g grant.Approvals) error {
			return g.Revoke(ctx, "git:process:git", decision)
		}, want: []announced{changed}},
		{name: "turn on", run: func(g grant.Approvals) error {
			_, err := g.TurnOn(ctx, nil, grant.Turn{Extension: gitID, Decision: decision})
			return err
		}, want: []announced{changed}},
		{name: "accept", run: func(g grant.Approvals) error {
			return g.Accept(ctx, gitID, gitAsk(), decision)
		}, want: []announced{changed}},
		{name: "register", run: func(g grant.Approvals) error {
			return g.Register(ctx, gitID, gitAsk())
		}},
		{name: "register bundled", run: func(g grant.Approvals) error {
			return g.RegisterBundled(ctx, gitID, gitAsk(), decision)
		}},
		{name: "remove", run: func(g grant.Approvals) error {
			return g.Remove(ctx, gitID)
		}},
		{name: "update", run: func(g grant.Approvals) error {
			_, err := g.Update(ctx, gitID, gitAsk())
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			grants, stored := newGrants()
			require.NoError(t, grants.Register(ctx, gitID, gitAsk()))

			require.NoError(t, tt.run(grants))

			require.Equal(t, tt.want, announcements(stored))
			requireIdentified(t, stored)
		})
	}
}

func requireIdentified(
	t *testing.T,
	stored *memory,
) {
	t.Helper()
	ids := map[string]struct{}{}
	for index, fact := range stored.facts {
		require.NotEmpty(t, fact.ID)
		require.Same(t, stored, stored.natives[index])
		ids[fact.ID] = struct{}{}
	}
	require.Len(t, ids, len(stored.facts))
}

func TestGrantChangesThatDoNotPersist(t *testing.T) {
	ctx := context.Background()
	broken := errors.New("store down")
	tests := []struct {
		name     string
		sabotage func(stored *memory)
	}{
		{name: "the save fails", sabotage: func(stored *memory) { stored.saveFail = broken }},
		{name: "the fact cannot be written", sabotage: func(stored *memory) { stored.emitFail = broken }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			grants, stored := newGrants()
			require.NoError(t, grants.Register(ctx, gitID, gitAsk()))
			tt.sabotage(stored)

			err := grants.Approve(ctx, "git:process:git", grant.Decision{Client: clientA, At: moment()})

			require.ErrorIs(t, err, broken)
			require.Empty(t, stored.facts)
			require.False(t, grant.IsApproved(stored.items[gitID].Grants, grant.Process("git")))
		})
	}
}

func TestTurnOnRestoresWhatItReplaced(t *testing.T) {
	ctx := context.Background()
	grants, _ := newGrants()
	require.NoError(t, grants.Register(ctx, gitID, gitAsk()))
	require.NoError(t, grants.Revoke(ctx, "git:mcp", grant.Decision{Client: clientA, At: moment()}))
	before, err := grants.List(ctx, gitID)
	require.NoError(t, err)
	kept := slices.Clone(before)
	restore, err := grants.TurnOn(ctx, nil, grant.Turn{Extension: gitID, Decision: grant.Decision{Client: clientB, Reviewed: "abc"}})
	require.NoError(t, err)

	require.NoError(t, restore(ctx, nil))

	listed, err := grants.List(ctx, gitID)
	require.NoError(t, err)
	require.Equal(t, kept, listed)
}
