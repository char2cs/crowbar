package provider_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/usecase/provider"
	domainagent "github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type fakeEngine struct {
	providers []domainagent.Provider
	choices   []domainagent.Provider
	models    map[string][]string
	level     string
	manifest  bool
	reports   []descriptor.Report
	uploaded  []byte
	catalog   agent.SlashCatalog
	saved     []domainagent.ProviderPreference
	err       error
}

func (f *fakeEngine) List(
	_ context.Context,
) (
	providers []domainagent.Provider,
	err error,
) {
	return f.providers, f.err
}

func (f *fakeEngine) Models(
	providerID string,
) []string {
	return f.models[providerID]
}

func (f *fakeEngine) Choices(
	_ context.Context,
) (
	providers []domainagent.Provider,
	err error,
) {
	return f.choices, f.err
}

func (f *fakeEngine) SetChoices(
	_ context.Context,
	prefs []domainagent.ProviderPreference,
) error {
	f.saved = prefs
	return f.err
}

func (f *fakeEngine) DefaultPermissionLevel(
	_ context.Context,
) (
	level string,
	err error,
) {
	return f.level, f.err
}

func (f *fakeEngine) SetDefaultPermissionLevel(
	_ context.Context,
	level string,
) error {
	f.level = level
	return f.err
}

func (f *fakeEngine) ManifestFetch(
	_ context.Context,
) (
	enabled bool,
	err error,
) {
	return f.manifest, f.err
}

func (f *fakeEngine) EnableManifestFetch(
	_ context.Context,
) error {
	f.manifest = true
	return f.err
}

func (f *fakeEngine) DisableManifestFetch(
	_ context.Context,
) error {
	f.manifest = false
	return f.err
}

func (f *fakeEngine) Descriptors(
	_ context.Context,
) (
	reports []descriptor.Report,
	err error,
) {
	return f.reports, f.err
}

func (f *fakeEngine) UploadDescriptor(
	_ context.Context,
	raw []byte,
) (
	id string,
	err error,
) {
	f.uploaded = raw
	return "uploaded", f.err
}

func (f *fakeEngine) RemoveDescriptor(
	_ context.Context,
	_ string,
) error {
	return f.err
}

func (f *fakeEngine) PlaceSlashCatalog(
	_ context.Context,
	_ string,
	_ string,
) (
	catalog agent.SlashCatalog,
	err error,
) {
	return agent.SlashCatalog{}, f.err
}

func (f *fakeEngine) SlashCatalog(
	_ context.Context,
	_ string,
) (
	catalog agent.SlashCatalog,
	err error,
) {
	return f.catalog, f.err
}

func TestNewServesTheEngineProviders(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		want []domainagent.Provider
	}{
		{name: "none offered", want: nil},
		{name: "one offered", want: []domainagent.Provider{{ID: "claude"}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			usecase := newUsecase(&fakeEngine{providers: tc.want})

			got, err := usecase.Catalog.List(t.Context())

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func newUsecase(
	engine *fakeEngine,
) provider.Usecase {
	return provider.New(engine, engine, engine, engine, engine, engine, nil)
}
