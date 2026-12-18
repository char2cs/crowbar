package grant_test

import (
	"context"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
)

const (
	gitID       = domain.ExtensionID("git")
	workflowsID = domain.ExtensionID("workflows")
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
	items map[domain.ExtensionID]grant.Book
}

func newMemory() *memory {
	return &memory{items: map[domain.ExtensionID]grant.Book{}}
}

func (m *memory) FindByKey(
	_ context.Context,
	id domain.ExtensionID,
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
	fn func(tx store.StoreTx[grant.Book, domain.ExtensionID]) error,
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
	id domain.ExtensionID,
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
	id domain.ExtensionID,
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
	*grant.Approvals,
	*memory,
) {
	store := newMemory()
	return grant.New(store, store), store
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
	grants *grant.Approvals,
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
	grants *grant.Approvals,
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
	grants, store := newGrants()
	require.NoError(t, grants.Register(context.Background(), gitID, gitAsk()))
	require.NoError(t, grants.Register(context.Background(), workflowsID, gitAsk()))

	require.NoError(t, grants.Remove(context.Background(), gitID))

	require.NotContains(t, store.items, gitID)
	require.Contains(t, store.items, workflowsID)
}

func TestOwner(t *testing.T) {
	grants, _ := newGrants()

	owner, err := grants.Owner("git:process:git")
	require.NoError(t, err)
	require.Equal(t, gitID, owner)

	_, err = grants.Owner("nothing")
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
