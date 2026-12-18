package registry_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife"
	extensionuse "github.com/char2cs/crowbar/api/internal/app/usecase/extension"
	"github.com/char2cs/crowbar/api/internal/app/usecase/permission"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

var (
	_ extensionuse.Records = (*registry.Registry)(nil)
	_ permission.Records   = (*registry.Registry)(nil)
)

type listCase struct {
	name      string
	installed []domain.ExtensionID
}

func TestList(t *testing.T) {
	tests := []listCase{
		{name: "no extension"},
		{name: "every installed extension", installed: []domain.ExtensionID{"alpha", "beta"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c listCase) check(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	for _, id := range c.installed {
		installed(ctx, t, reg, offer(id))
	}

	listed, err := reg.List(ctx)

	require.NoError(t, err)
	var ids []domain.ExtensionID
	for _, held := range listed {
		ids = append(ids, held.ID)
	}
	assert.ElementsMatch(t, c.installed, ids)
}

var _ extensionlife.QueueFailures = (*registry.Registry)(nil)

func TestFailListsAQueueFailureForAnUnknownExtension(t *testing.T) {
	reg := registry.New(newBackend(), newShelf(), newBackend())

	require.NoError(t, reg.Fail(t.Context(), "quill", "bad digest"))

	held, err := reg.Find(t.Context(), "quill")
	require.NoError(t, err)
	require.NotNil(t, held)
	assert.Equal(t, "queue-failed", string(held.State))
	assert.Equal(t, "bad digest", held.Reason)
}

func TestFailLeavesAnInstalledExtensionAlone(t *testing.T) {
	reg := registry.New(newBackend(), newShelf(), newBackend())
	installed(t.Context(), t, reg, offer("quill"))

	require.NoError(t, reg.Fail(t.Context(), "quill", "bad digest"))

	held, err := reg.Find(t.Context(), "quill")
	require.NoError(t, err)
	assert.Equal(t, "off", string(held.State))
	assert.Empty(t, held.Reason)
}

func TestGrantsAreTheRegistrys(t *testing.T) {
	ctx := context.Background()
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.0.0"))

	require.NoError(t, e.registry.Grants().Check(ctx, gitID, capWrite))
	require.ErrorIs(t, e.registry.Grants().Check(ctx, gitID, capMCP), model.ErrDenied)
	require.NoError(t, e.registry.Grants().Revoke(ctx, "git:"+string(capWrite), registryDecision()))
	require.ErrorIs(t, e.registry.Grants().Check(ctx, gitID, capWrite), model.ErrDenied)
}

func TestHostsAreTheApprovedNetGrants(t *testing.T) {
	ctx := context.Background()
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.0.0"))

	hosts, err := e.registry.Hosts(ctx, gitID)
	require.NoError(t, err)
	assert.Equal(t, []string{"avatars.githubusercontent.com"}, hosts)

	require.NoError(t, e.registry.Grants().Revoke(ctx, "git:net:avatars.githubusercontent.com", registryDecision()))
	hosts, err = e.registry.Hosts(ctx, gitID)
	require.NoError(t, err)
	assert.Empty(t, hosts)

	none, err := e.registry.Hosts(ctx, "other")
	require.NoError(t, err)
	assert.Empty(t, none)
}

func TestToolsFollowEnablement(t *testing.T) {
	ctx := context.Background()
	e := newEnrolment(t)

	require.NoError(t, e.enroll("1.0.0"))
	tools := e.registry.Tools(gitID)
	require.Len(t, tools, 8)
	assert.Equal(t, "branch_out", tools[0].Name)
	assert.JSONEq(t, baseSchema, string(tools[0].Schema))
	assert.True(t, tools[5].ReadOnly)
	assert.Equal(t, registry.ToolSelection{Included: []string{"git"}}, e.registry.Hermes([]string{"git"}))

	require.NoError(t, e.registry.Disable(ctx, gitID))
	assert.Empty(t, e.registry.Tools(gitID))
	assert.Empty(t, e.registry.Hermes([]string{"git"}).Included)

	require.NoError(t, e.registry.Enable(ctx, gitID))
	assert.Len(t, e.registry.Tools(gitID), 8)

	require.NoError(t, e.registry.Disable(ctx, gitID))
	assert.Empty(t, e.registry.Tools(gitID))
}

func TestHermesLeavesWhatDoesNotFit(t *testing.T) {
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.0.0"))

	selection := e.registry.Hermes([]string{"other", "git"})

	assert.Equal(t, []string{"git"}, selection.Included)
	assert.Empty(t, selection.Left)
}

func registryDecision() registry.Decision {
	return registry.Decision{Client: "test", At: stamp()}
}

func TestCatalogueMarksUnavailable(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	installed(ctx, t, reg, offer("alpha", forge10))
	before := reg.Catalogue()

	require.NoError(t, reg.Enable(ctx, "alpha"))
	on := reg.Catalogue()
	require.NoError(t, reg.Disable(ctx, "alpha"))
	off := reg.Catalogue()
	require.NoError(t, reg.Remove(ctx, "alpha"))
	gone := reg.Catalogue()

	require.Len(t, before.Interfaces, 1)
	assert.False(t, before.Interfaces[0].Available)
	assert.True(t, on.Interfaces[0].Available)
	assert.Equal(t, []registry.Function{{Name: "pull-request-for"}}, on.Interfaces[0].Functions)
	assert.False(t, off.Interfaces[0].Available)
	assert.Empty(t, gone.Interfaces)
	assert.Less(t, before.Revision, on.Revision)
	assert.Less(t, on.Revision, off.Revision)
}

func TestCatalogueCarriesEventSchemas(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	given := offer("alpha")
	schema := json.RawMessage(`{"type":"object"}`)
	given.Provides = []registry.Interface{{
		Ref:    forge10,
		Events: []registry.Event{{Name: "forge.pr-changed", Schema: schema}},
	}}
	installed(ctx, t, reg, given)

	got := reg.Catalogue().Interfaces

	require.Len(t, got, 1)
	assert.Equal(t, forge, got[0].Interface)
	assert.Equal(t, "1.0.0", got[0].Version)
	assert.Equal(t, []registry.Event{{Name: "forge.pr-changed", Schema: schema}}, got[0].Events)
}
