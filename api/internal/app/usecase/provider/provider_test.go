package provider_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/app/usecase/provider"
	domainagent "github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var errEngine = errors.New("engine failed")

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
	return provider.New(engine, engine, engine, engine, engine, engine)
}

func TestReplaceChoicesRefusesBadPreferences(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		prefs []domainagent.ProviderPreference
	}{
		{name: "empty id", prefs: []domainagent.ProviderPreference{{ProviderID: ""}}},
		{
			name: "duplicate id",
			prefs: []domainagent.ProviderPreference{
				{ProviderID: "claude"},
				{ProviderID: "claude", Priority: 1},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			engine := &fakeEngine{}
			usecase := newUsecase(engine)

			_, err := usecase.Selection.ReplaceChoices(t.Context(), tc.prefs)

			assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
			assert.Nil(t, engine.saved)
		})
	}
}

func TestReplaceChoicesReturnsTheResolvedChoices(t *testing.T) {
	t.Parallel()

	prefs := []domainagent.ProviderPreference{{ProviderID: "claude", Disabled: true}}
	engine := &fakeEngine{choices: []domainagent.Provider{{ID: "claude"}}}
	usecase := newUsecase(engine)

	got, err := usecase.Selection.ReplaceChoices(t.Context(), prefs)

	require.NoError(t, err)
	assert.Equal(t, prefs, engine.saved)
	assert.Equal(t, engine.choices, got)
}

func TestReadsMapToTheEngine(t *testing.T) {
	t.Parallel()

	engine := &fakeEngine{
		choices:  []domainagent.Provider{{ID: "claude", Enabled: true}},
		models:   map[string][]string{"claude": {"opus"}},
		level:    "trusted",
		manifest: true,
		reports:  []descriptor.Report{{ID: "claude"}},
		catalog:  agent.SlashCatalog{ProviderID: "claude"},
	}
	usecase := newUsecase(engine)

	choices, choicesErr := usecase.Catalog.Choices(t.Context())
	level, levelErr := usecase.Selection.DefaultPermissionLevel(t.Context())
	manifest, manifestErr := usecase.Manifest.ManifestFetch(t.Context())
	reports, reportsErr := usecase.Descriptors.Descriptors(t.Context())
	catalog, catalogErr := usecase.Slash.SlashCatalog(t.Context(), "thread")

	require.NoError(t, choicesErr)
	require.NoError(t, levelErr)
	require.NoError(t, manifestErr)
	require.NoError(t, reportsErr)
	require.NoError(t, catalogErr)
	assert.Equal(t, engine.choices, choices)
	assert.Equal(t, []string{"opus"}, usecase.Catalog.Models("claude"))
	assert.Equal(t, "trusted", level)
	assert.True(t, manifest)
	assert.Equal(t, engine.reports, reports)
	assert.Equal(t, "claude", catalog.ProviderID)
}

func TestWritesMapToTheEngine(t *testing.T) {
	t.Parallel()

	engine := &fakeEngine{manifest: true}
	usecase := newUsecase(engine)

	require.NoError(t, usecase.Selection.SetDefaultPermissionLevel(t.Context(), "guarded"))
	require.NoError(t, usecase.Manifest.DisableManifestFetch(t.Context()))
	disabled := engine.manifest
	require.NoError(t, usecase.Manifest.EnableManifestFetch(t.Context()))
	id, err := usecase.Descriptors.UploadDescriptor(t.Context(), []byte("id: x"))

	require.NoError(t, err)
	assert.Equal(t, "guarded", engine.level)
	assert.False(t, disabled)
	assert.True(t, engine.manifest)
	assert.Equal(t, "uploaded", id)
	assert.Equal(t, []byte("id: x"), engine.uploaded)
}

func TestInputIsValidatedBeforeTheEngine(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		call func(provider.Usecase) error
	}{
		{
			name: "empty descriptor",
			call: func(u provider.Usecase) error {
				_, err := u.Descriptors.UploadDescriptor(t.Context(), nil)
				return err
			},
		},
		{
			name: "slash catalog without thread",
			call: func(u provider.Usecase) error {
				_, err := u.Slash.SlashCatalog(t.Context(), "")
				return err
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			engine := &fakeEngine{}

			err := tc.call(newUsecase(engine))

			assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
			assert.Nil(t, engine.uploaded)
		})
	}
}

func TestEngineErrorsAreWrapped(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		call func(provider.Usecase) error
	}{
		{name: "list", call: func(u provider.Usecase) error { _, err := u.Catalog.List(t.Context()); return err }},
		{name: "choices", call: func(u provider.Usecase) error { _, err := u.Catalog.Choices(t.Context()); return err }},
		{
			name: "replace choices",
			call: func(u provider.Usecase) error { _, err := u.Selection.ReplaceChoices(t.Context(), nil); return err },
		},
		{
			name: "default level",
			call: func(u provider.Usecase) error { _, err := u.Selection.DefaultPermissionLevel(t.Context()); return err },
		},
		{
			name: "set default level",
			call: func(u provider.Usecase) error { return u.Selection.SetDefaultPermissionLevel(t.Context(), "x") },
		},
		{name: "manifest", call: func(u provider.Usecase) error { _, err := u.Manifest.ManifestFetch(t.Context()); return err }},
		{name: "enable manifest", call: func(u provider.Usecase) error { return u.Manifest.EnableManifestFetch(t.Context()) }},
		{name: "disable manifest", call: func(u provider.Usecase) error { return u.Manifest.DisableManifestFetch(t.Context()) }},
		{name: "descriptors", call: func(u provider.Usecase) error { _, err := u.Descriptors.Descriptors(t.Context()); return err }},
		{
			name: "upload",
			call: func(u provider.Usecase) error {
				_, err := u.Descriptors.UploadDescriptor(t.Context(), []byte("x"))
				return err
			},
		},
		{
			name: "slash catalog",
			call: func(u provider.Usecase) error { _, err := u.Slash.SlashCatalog(t.Context(), "thread"); return err },
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := tc.call(newUsecase(&fakeEngine{err: errEngine}))

			require.ErrorIs(t, err, errEngine)
		})
	}
}

func TestSlashCatalogMapsTheEngineCatalogToTheView(t *testing.T) {
	t.Parallel()

	withItem := agent.SlashCatalog{ProviderID: "claude", Completeness: "complete", Warnings: []string{"slow"}}
	withItem.Items = append(withItem.Items, struct {
		ID          string
		Kind        string
		Label       string
		Description string
		InsertText  string
		Source      string
		Terminal    bool
	}{ID: "compact", Kind: "builtin", Label: "/compact", Description: "d", InsertText: "/compact ", Source: "builtin", Terminal: true})
	tests := []struct {
		name    string
		catalog agent.SlashCatalog
		want    model.ProviderSlashCatalogView
	}{
		{
			name:    "carries every item field",
			catalog: withItem,
			want: model.ProviderSlashCatalogView{
				ProviderID: "claude", Completeness: "complete", Warnings: []string{"slow"},
				Items: []model.ProviderSlashItemView{{
					ID: "compact", Kind: "builtin", Label: "/compact", Description: "d",
					InsertText: "/compact ", Source: "builtin", Terminal: true,
				}},
			},
		},
		{
			name:    "an empty catalogue keeps its lists",
			catalog: agent.SlashCatalog{ProviderID: "codex"},
			want: model.ProviderSlashCatalogView{
				ProviderID: "codex", Items: []model.ProviderSlashItemView{}, Warnings: []string{},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := newUsecase(&fakeEngine{catalog: tc.catalog}).Slash.SlashCatalog(t.Context(), "thread")

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}
