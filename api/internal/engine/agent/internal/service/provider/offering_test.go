package provider_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	providers "github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/provider"
)

const claudeID = "claude"

type offered struct{}

func (offered) Providers(
	context.Context,
) (
	[]agent.Provider,
	error,
) {
	return []agent.Provider{{ID: claudeID}}, nil
}

type choices struct {
	prefs []agent.ProviderPreference
}

func (c *choices) List(
	context.Context,
) (
	listed []agent.Provider,
	err error,
) {
	listed = []agent.Provider{}
	for _, pref := range c.prefs {
		listed = append(listed, agent.Provider{ID: pref.ProviderID, Enabled: !pref.Disabled})
	}
	return listed, nil
}

func (c *choices) Replace(
	_ context.Context,
	prefs []agent.ProviderPreference,
) error {
	c.prefs = prefs
	return nil
}

func (c *choices) Forget(
	_ context.Context,
	id string,
) error {
	c.prefs = slices.DeleteFunc(c.prefs, func(p agent.ProviderPreference) bool { return p.ProviderID == id })
	return nil
}

func (c *choices) Default(
	context.Context,
) (
	string,
	error,
) {
	return claudeID, nil
}

func (c *choices) MCPEnabled(
	context.Context,
	string,
) (
	bool,
	error,
) {
	return true, nil
}

func (c *choices) RequireEnabled(
	context.Context,
	string,
) error {
	return nil
}

type defaultLevel struct {
	level string
}

func (d *defaultLevel) Get(
	context.Context,
) (
	string,
	error,
) {
	return d.level, nil
}

func (d *defaultLevel) Set(
	_ context.Context,
	level string,
) error {
	for _, known := range setting.PermissionLevels() {
		if known == level {
			d.level = level
			return nil
		}
	}
	return errors.New("unknown level")
}

type manifestSwitch struct {
	off bool
}

func (m *manifestSwitch) Enabled(
	context.Context,
) (
	bool,
	error,
) {
	return !m.off, nil
}

func (m *manifestSwitch) Enable(
	context.Context,
) error {
	m.off = false
	return nil
}

func (m *manifestSwitch) Disable(
	context.Context,
) error {
	m.off = true
	return nil
}

type reportedDescriptors struct{}

func (reportedDescriptors) Reports(
	context.Context,
) (
	[]descriptor.Report,
	error,
) {
	return []descriptor.Report{{}}, nil
}

func (reportedDescriptors) Blocked(
	context.Context,
) (
	map[string]error,
	error,
) {
	return nil, nil
}

func (reportedDescriptors) Install(
	context.Context,
	[]byte,
) (
	string,
	error,
) {
	return "", errors.New("refused upload")
}

func (reportedDescriptors) Require(
	context.Context,
	string,
) error {
	return nil
}

func (reportedDescriptors) Remove(
	ctx context.Context,
	id string,
	inUse func(ctx context.Context, id string) (bool, error),
	forget func(ctx context.Context, id string) error,
) error {
	if used, err := inUse(ctx, id); used || err != nil {
		return errors.Join(errInUse, err)
	}
	return forget(ctx, id)
}

var (
	errInUse  = errors.New("in use")
	errModels = errors.New("cache is not writable")
)

type discovered struct {
	forgotten []string
	err       error
}

func (d *discovered) Forget(id string) error {
	d.forgotten = append(d.forgotten, id)
	return d.err
}

type usedProviders []string

func (u usedProviders) AwaitUnused(
	_ context.Context,
	providerID string,
) (
	used bool,
	err error,
) {
	return slices.Contains(u, providerID), nil
}

type undiscovered struct{}

func (undiscovered) Models(
	string,
) []string {
	return nil
}

func (undiscovered) DefaultModel(
	string,
) string {
	return ""
}

type unknownThreads struct{}

func (unknownThreads) Get(
	context.Context,
	string,
) (
	record.Record,
	error,
) {
	return record.Record{}, errors.New("no such thread")
}

func newService() provider.Provider {
	chosen := &choices{}
	return provider.New(provider.Deps{
		Offers:   offered{},
		Choices:  providers.Choices{Listing: chosen, Enabling: chosen},
		Defaults: &defaultLevel{level: setting.PermissionLevels()[0]},
		Gate:     reportedDescriptors{},
		Live:     discovery.Discovery{ModelLookup: undiscovered{}},
		Manifest: discovery.ManifestFetch{Toggle: &manifestSwitch{}},
		Records:  unknownThreads{},
	})
}

func TestProvidersList_OffersTheShippedProviders(t *testing.T) {
	offering := newService()

	offered, err := offering.List(t.Context())

	require.NoError(t, err)
	ids := make([]string, 0, len(offered))
	for _, p := range offered {
		ids = append(ids, p.ID)
	}
	assert.Contains(t, ids, claudeID)
}

func TestProvidersSetChoices_ChangesWhatChoicesReports(t *testing.T) {
	offering := newService()

	require.NoError(t, offering.SetChoices(t.Context(), []agent.ProviderPreference{
		{ProviderID: claudeID, Priority: 1, Disabled: true},
	}))
	choices, err := offering.Choices(t.Context())

	require.NoError(t, err)
	enabled := map[string]bool{}
	for _, p := range choices {
		enabled[p.ID] = p.Enabled
	}
	assert.False(t, enabled[claudeID])
}

func TestProvidersModels_ListsNothingBeforeDiscoveryRuns(t *testing.T) {
	offering := newService()

	assert.Empty(t, offering.Models(claudeID))
}

func TestProvidersDefaultPermissionLevel_ReturnsWhatWasSet(t *testing.T) {
	offering := newService()
	level := setting.PermissionLevels()[1]

	require.NoError(t, offering.SetDefaultPermissionLevel(t.Context(), level))
	got, err := offering.DefaultPermissionLevel(t.Context())

	require.NoError(t, err)
	assert.Equal(t, level, got)
}

func TestProvidersManifestFetch_FollowsTheSwitch(t *testing.T) {
	offering := newService()
	initial, err := offering.ManifestFetch(t.Context())
	require.NoError(t, err)

	require.NoError(t, offering.DisableManifestFetch(t.Context()))
	off, err := offering.ManifestFetch(t.Context())
	require.NoError(t, err)
	require.NoError(t, offering.EnableManifestFetch(t.Context()))
	on, err := offering.ManifestFetch(t.Context())
	require.NoError(t, err)

	assert.True(t, initial)
	assert.False(t, off)
	assert.True(t, on)
}

func TestProvidersDescriptors_ReportsTheShippedOnesAndRefusesAnUpload(t *testing.T) {
	offering := newService()

	reports, err := offering.Descriptors(t.Context())
	_, uploadErr := offering.UploadDescriptor(t.Context(), []byte("junk"))

	require.NoError(t, err)
	assert.NotEmpty(t, reports)
	require.Error(t, uploadErr)
}

func TestProvidersRemoveDescriptor(t *testing.T) {
	stored := []agent.ProviderPreference{{ProviderID: "mine"}, {ProviderID: claudeID}}
	tests := []struct {
		name          string
		used          usedProviders
		models        *discovered
		wantErr       error
		wantForgotten []string
		wantLeft      []string
	}{
		{name: "forgets its models and its preference", models: &discovered{}, wantForgotten: []string{"mine"}, wantLeft: []string{claudeID}},
		{name: "a running session keeps everything", used: usedProviders{"mine"}, models: &discovered{}, wantErr: errInUse, wantLeft: []string{"mine", claudeID}},
		{name: "a failure to forget its models keeps its preference", models: &discovered{err: errModels}, wantErr: errModels, wantForgotten: []string{"mine"}, wantLeft: []string{"mine", claudeID}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chosen := &choices{prefs: slices.Clone(stored)}
			offering := provider.New(provider.Deps{
				Choices: providers.Choices{Listing: chosen, Enabling: chosen}, Gate: reportedDescriptors{}, Models: tt.models, Runners: tt.used,
			})

			err := offering.RemoveDescriptor(t.Context(), "mine")

			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.wantForgotten, tt.models.forgotten)
			left := make([]string, 0, len(chosen.prefs))
			for _, pref := range chosen.prefs {
				left = append(left, pref.ProviderID)
			}
			assert.Equal(t, tt.wantLeft, left)
		})
	}
}

func TestProvidersDefaultPermissionLevel_StartsAtAShippedLevel(t *testing.T) {
	offering := newService()

	got, err := offering.DefaultPermissionLevel(t.Context())

	require.NoError(t, err)
	assert.Contains(t, setting.PermissionLevels(), got)
}

func TestProvidersSetDefaultPermissionLevel_RefusesAnUnknownLevel(t *testing.T) {
	offering := newService()

	err := offering.SetDefaultPermissionLevel(t.Context(), "no-such-level")

	require.Error(t, err)
}

func TestProvidersSlashCatalog_RefusesAnUnknownThread(t *testing.T) {
	offering := newService()

	_, err := offering.SlashCatalog(t.Context(), "nope")

	require.Error(t, err)
}
