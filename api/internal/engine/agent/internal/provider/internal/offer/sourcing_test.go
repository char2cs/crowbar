package offer_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider/internal/offer"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type listingStub struct {
	listed []*descriptor.Descriptor
	err    error
}

func (l listingStub) List(
	context.Context,
	func(raw []byte) bool,
) (
	[]*descriptor.Descriptor,
	error,
) {
	return l.listed, l.err
}

type inventoryStub struct {
	models         []string
	efforts        map[string][]string
	defaultModel   string
	defaultEfforts map[string]string
}

func (i inventoryStub) Models(*descriptor.Descriptor) []string {
	return i.models
}

func (i inventoryStub) Efforts(
	_ *descriptor.Descriptor,
	model string,
) []string {
	return i.efforts[model]
}

func (i inventoryStub) Refresh(
	context.Context,
	*descriptor.Descriptor,
) {
}

func (i inventoryStub) DefaultModel(*descriptor.Descriptor) string {
	return i.defaultModel
}

func (i inventoryStub) DefaultEffort(
	_ *descriptor.Descriptor,
	model string,
) string {
	return i.defaultEfforts[model]
}

type binPathStub map[string]string

func (b binPathStub) Resolve(name string) string {
	if path, ok := b[name]; ok {
		return path
	}
	return name
}

func addedByUser(id string) bool {
	return id == "mine"
}

func shipped(
	t *testing.T,
	id string,
) *descriptor.Descriptor {
	t.Helper()
	d, err := descriptor.New("").Get(t.Context(), id, nil)
	require.NoError(t, err)
	return d
}

func TestOffers_Providers_DescribesEachDescriptor(t *testing.T) {
	claude := shipped(t, "claude")
	installed := filepath.Join(t.TempDir(), "claude")
	require.NoError(t, os.WriteFile(installed, nil, 0o600))
	inventory := inventoryStub{
		models:         []string{"m1", "m2"},
		efforts:        map[string][]string{"": {"low"}, "m1": {"low", "high"}},
		defaultModel:   "m1",
		defaultEfforts: map[string]string{"m1": "low"},
	}
	offers := offer.NewSource(listingStub{listed: []*descriptor.Descriptor{claude}}.List, inventory, inventory, binPathStub{claude.Spawn.Cmd: installed}, addedByUser)

	got, err := offers.Providers(t.Context())

	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, claude.ID, got[0].ID)
	assert.Equal(t, claude.DisplayName, got[0].DisplayName)
	assert.Equal(t, claude.SignIn, got[0].SignIn)
	assert.True(t, got[0].Connected)
	assert.Equal(t, []string{"m1", "m2"}, got[0].Models)
	assert.Equal(t, "m1", got[0].DefaultModel)
	assert.Equal(t, map[string][]string{"": {"low"}, "m1": {"low", "high"}}, got[0].Efforts)
	assert.Equal(t, map[string]string{"m1": "low"}, got[0].DefaultEfforts)
	assert.Equal(t, claude.DeclaredEvents(), got[0].ActivityEvents)
	assert.Equal(t, claude.Runtime.Hotswap, got[0].Hotswap)
	assert.Equal(t, claude.Model != nil, got[0].ModelSelect)
	assert.Equal(t, claude.Effort != nil, got[0].EffortSelect)
	assert.Equal(t, claude.SurfaceStartHere(descriptor.SurfaceTerminal), got[0].TerminalStartHere)
	assert.False(t, got[0].Enabled)
	assert.False(t, got[0].Custom)
	assert.True(t, got[0].MCPSupported)
}

func TestOffers_Providers_SaysWhichTheUserAdded(t *testing.T) {
	listed := []*descriptor.Descriptor{{ID: "codex"}, {ID: "mine"}}
	offers := offer.NewSource(listingStub{listed: listed}.List, inventoryStub{}, inventoryStub{}, binPathStub{}, addedByUser)

	got, err := offers.Providers(t.Context())

	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.False(t, got[0].Custom)
	assert.True(t, got[1].Custom)
}

func TestOffers_Providers_OfferedAbilities(t *testing.T) {
	tests := []struct {
		name       string
		d          *descriptor.Descriptor
		compaction bool
		shellStop  bool
		terminal   bool
		levels     []string
	}{
		{
			name: "declares nothing",
			d:    &descriptor.Descriptor{ID: "bare"},
		},
		{
			name: "outbound compaction and shell stop events",
			d: &descriptor.Descriptor{ID: "sender", Events: descriptor.EventTable{
				"compact_start": {Out: descriptor.WireRef{"compact"}},
				"shell_stop":    {Out: descriptor.WireRef{"stop"}},
			}},
			compaction: true,
			shellStop:  true,
		},
		{
			name: "inbound events are not abilities",
			d: &descriptor.Descriptor{ID: "listener", Events: descriptor.EventTable{
				"compact_start": {},
			}},
		},
		{
			name:     "a non-api transport has a terminal",
			d:        &descriptor.Descriptor{ID: "tty", Runtime: descriptor.RuntimeSpec{Transport: "pty"}},
			terminal: true,
		},
		{
			name: "an api transport with an attach command has a terminal",
			d: &descriptor.Descriptor{ID: "attach", Runtime: descriptor.RuntimeSpec{
				Transport: "api",
				API:       descriptor.APISpec{Attach: []string{"cli", "attach"}},
			}},
			terminal: true,
		},
		{
			name: "permission levels follow the canonical order",
			d: &descriptor.Descriptor{ID: "levels", PermissionLevels: &descriptor.PermissionSpec{
				Levels: map[string]descriptor.PermissionLevelSpec{"full-auto": {}, "guarded": {}},
			}},
			levels: []string{"guarded", "full-auto"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			offers := offer.NewSource(listingStub{listed: []*descriptor.Descriptor{onAPI(tc.d)}}.List, inventoryStub{}, inventoryStub{}, binPathStub{}, addedByUser)

			got, err := offers.Providers(t.Context())

			require.NoError(t, err)
			require.Len(t, got, 1)
			assert.Equal(t, tc.compaction, got[0].Compaction)
			assert.Equal(t, tc.shellStop, got[0].ShellStop)
			assert.Equal(t, tc.terminal, got[0].HasTerminal)
			assert.Equal(t, tc.levels, got[0].PermissionLevels)
			assert.False(t, got[0].Connected)
			assert.Nil(t, got[0].Efforts)
			assert.Nil(t, got[0].DefaultEfforts)
		})
	}
}

func onAPI(
	d *descriptor.Descriptor,
) *descriptor.Descriptor {
	if d.Runtime.Transport == "" {
		d.Runtime.Transport = "api"
	}
	return d
}

func TestOffers_Providers_ListingFailure(t *testing.T) {
	boom := errors.New("boom")
	offers := offer.NewSource(listingStub{err: boom}.List, inventoryStub{}, inventoryStub{}, binPathStub{}, addedByUser)

	_, err := offers.Providers(t.Context())

	require.ErrorIs(t, err, boom)
}
