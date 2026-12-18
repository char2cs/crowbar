package registry_test

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const (
	forge   = "crowbar:forge/hosting"
	forge10 = forge + "@1.0.0"
	forge12 = forge + "@1.2.0"
	forge20 = forge + "@2.0.0"
)

type backend struct {
	rows  map[domain.ExtensionID]registry.Record
	facts []event.Fact
}

func newBackend() *backend {
	return &backend{rows: map[domain.ExtensionID]registry.Record{}}
}

func (b *backend) FindByKey(
	_ context.Context,
	id domain.ExtensionID,
) (
	*registry.Record,
	error,
) {
	row, ok := b.rows[id]
	if !ok {
		return nil, nil
	}
	return &row, nil
}

func (b *backend) Save(
	_ context.Context,
	item registry.Record,
) error {
	b.rows[item.ID] = item
	return nil
}

func (b *backend) Delete(
	_ context.Context,
	id domain.ExtensionID,
) error {
	delete(b.rows, id)
	return nil
}

func (b *backend) Atomically(
	_ context.Context,
	fn func(tx store.StoreTx[registry.Record, domain.ExtensionID]) error,
) error {
	return fn(b)
}

func (b *backend) Native() any { return b }

func (b *backend) FindAll(
	_ context.Context,
) (
	[]registry.Record,
	error,
) {
	return slices.Collect(maps.Values(b.rows)), nil
}

func (b *backend) Emit(
	_ context.Context,
	_ any,
	fact event.Fact,
) error {
	b.facts = append(b.facts, fact)
	return nil
}

func candidate(
	id domain.ExtensionID,
) registry.Candidate {
	return registry.Candidate{ID: id, Release: registry.Release{Version: "1.0.0", Digest: "d"}}
}

func offer(
	id domain.ExtensionID,
	refs ...string,
) registry.Offer {
	provides := make([]registry.Interface, 0, len(refs))
	for _, ref := range refs {
		provides = append(provides, registry.Interface{Ref: ref, Functions: []registry.Function{{Name: "pull-request-for"}}})
	}
	return registry.Offer{ID: id, Provides: provides}
}

func requireCode(
	t *testing.T,
	want problem.Code,
	err error,
) {
	t.Helper()
	if want == "" {
		require.NoError(t, err)
		return
	}
	require.Error(t, err)
	assert.Equal(t, want, problem.CodeOf(err))
}

func installed(
	ctx context.Context,
	t *testing.T,
	reg *registry.Registry,
	given registry.Offer,
) {
	t.Helper()
	require.NoError(t, reg.Install(ctx, candidate(given.ID)))
	require.NoError(t, reg.Declare(given))
}

func TestEnableRefusesSecondProviderOfSameMajor(t *testing.T) {
	tests := []struct {
		name    string
		second  string
		code    problem.Code
		desire  string
		mention string
	}{
		{"same major", forge12, problem.Forbidden, "disabled", "alpha"},
		{"other major", forge20, "", "enabled", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			reg := registry.New(newBackend(), newShelf(), newBackend())
			installed(ctx, t, reg, offer("alpha", forge10))
			installed(ctx, t, reg, offer("hub", tt.second))
			require.NoError(t, reg.Enable(ctx, "alpha"))

			err := reg.Enable(ctx, "hub")

			requireCode(t, tt.code, err)
			hub, findErr := reg.Find(ctx, "hub")
			require.NoError(t, findErr)
			assert.Equal(t, tt.desire, string(hub.Desired))
			assert.Contains(t, fmt.Sprint(err), tt.mention)
		})
	}
}

func TestEnableAfterProviderDisabled(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	installed(ctx, t, reg, offer("alpha", forge10))
	installed(ctx, t, reg, offer("hub", forge10))
	require.NoError(t, reg.Enable(ctx, "alpha"))
	require.NoError(t, reg.Disable(ctx, "alpha"))

	require.NoError(t, reg.Enable(ctx, "hub"))
	require.NoError(t, reg.Enable(ctx, "hub"))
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

func TestRoute(t *testing.T) {
	tests := []struct {
		name      string
		requested string
		provider  domain.ExtensionID
		code      problem.Code
	}{
		{"compatible minor", forge10, "alpha", ""},
		{"requested minor too new", forge + "@1.3.0", "", problem.NotFound},
		{"other major", forge20, "", problem.NotFound},
		{"unknown interface", "crowbar:none/x@1.0.0", "", problem.NotFound},
		{"malformed", "forge", "", problem.InvalidArgument},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			reg := registry.New(newBackend(), newShelf(), newBackend())
			installed(ctx, t, reg, offer("alpha", forge12))
			require.NoError(t, reg.Enable(ctx, "alpha"))

			got, err := reg.Route(tt.requested)

			requireCode(t, tt.code, err)
			assert.Equal(t, tt.provider, got.Provider)
		})
	}
}

func TestStateChangesEmitExtensionChanged(t *testing.T) {
	ctx := context.Background()
	store := newBackend()
	reg := registry.New(store, newShelf(), store)
	installed(ctx, t, reg, offer("alpha"))

	require.NoError(t, reg.Enable(ctx, "alpha"))
	require.NoError(t, reg.Disable(ctx, "alpha"))
	require.NoError(t, reg.Remove(ctx, "alpha"))

	assert.Equal(t, []string{"off", "idle", "off", "off"}, factStates(t, store.facts))
}

func factStates(
	t *testing.T,
	facts []event.Fact,
) (
	states []string,
) {
	t.Helper()
	for _, fact := range facts {
		assert.Equal(t, event.ExtensionChanged, fact.Name)
		var payload struct{ State string }
		require.NoError(t, json.Unmarshal(fact.Payload, &payload))
		states = append(states, payload.State)
	}
	return states
}

func TestContributionsFollowEnablement(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	installed(ctx, t, reg, offer("alpha"))

	assert.Empty(t, reg.Contributions().Entries)
	require.NoError(t, reg.Enable(ctx, "alpha"))
	on := reg.Contributions()
	require.NoError(t, reg.Disable(ctx, "alpha"))
	off := reg.Contributions()

	require.Len(t, on.Entries, 1)
	assert.Equal(t, "alpha", on.Entries[0].ID)
	assert.Empty(t, off.Entries)
	assert.Less(t, on.Revision, off.Revision)
}

func TestSettingsAndUsesSurviveDisable(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	given := offer("alpha")
	given.Entry.Contributions.Settings = []registry.Setting{{Key: "git.compact", Type: "boolean", Scope: "global"}}
	given.Uses = []string{forge10}
	installed(ctx, t, reg, given)
	require.NoError(t, reg.Enable(ctx, "alpha"))
	require.NoError(t, reg.Disable(ctx, "alpha"))

	assert.Equal(t, given.Entry.Contributions.Settings, reg.Settings("alpha"))
	assert.Equal(t, []string{forge10}, reg.Uses("alpha"))
	require.NoError(t, reg.Remove(ctx, "alpha"))
	assert.Empty(t, reg.Settings("alpha"))
}

func TestDeclareRejects(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name  string
		given registry.Offer
		code  problem.Code
	}{
		{"malformed interface", offer("alpha", "forge"), problem.InvalidArgument},
		{"enabled extension", offer("alpha", forge10), problem.InvalidArgument},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reg := registry.New(newBackend(), newShelf(), newBackend())
			installed(ctx, t, reg, offer("alpha", forge10))
			require.NoError(t, reg.Enable(ctx, "alpha"))

			assert.Equal(t, tt.code, problem.CodeOf(reg.Declare(tt.given)))
		})
	}
}

func TestEnableUnknown(t *testing.T) {
	reg := registry.New(newBackend(), newShelf(), newBackend())

	err := reg.Enable(context.Background(), "alpha")

	assert.Equal(t, problem.NotFound, problem.CodeOf(err))
}

func TestInstall(t *testing.T) {
	tests := []struct {
		name    string
		offered registry.Candidate
		wantErr bool
	}{
		{"same release", candidate("hub"), false},
		{"other digest", registry.Candidate{ID: "hub", Release: registry.Release{Version: "1.0.0", Digest: "x"}}, true},
		{"newer version", registry.Candidate{ID: "hub", Release: registry.Release{Version: "1.1.0", Digest: "x"}}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			reg := registry.New(newBackend(), newShelf(), newBackend())
			require.NoError(t, reg.Install(ctx, candidate("hub")))

			err := reg.Install(ctx, tt.offered)

			assert.Equal(t, tt.wantErr, err != nil)
			found, findErr := reg.Find(ctx, "hub")
			require.NoError(t, findErr)
			assert.Equal(t, "1.0.0", string(found.Current.Version))
		})
	}
}

func TestRouteProviderOff(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	installed(ctx, t, reg, offer("alpha", forge12))
	require.NoError(t, reg.Enable(ctx, "alpha"))
	require.NoError(t, reg.Disable(ctx, "alpha"))

	_, err := reg.Route(forge10)

	requireCode(t, problem.Unavailable, err)
	assert.ErrorContains(t, err, "alpha is off")
}

func TestRemoveRefusesWhatIsOn(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	installed(ctx, t, reg, offer("alpha"))
	require.NoError(t, reg.Enable(ctx, "alpha"))

	require.ErrorIs(t, reg.Remove(ctx, "alpha"), registry.ErrStillOn)
}
