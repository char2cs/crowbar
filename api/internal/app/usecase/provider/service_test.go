package provider_test

import (
	"testing"

	domainagent "github.com/char2cs/crowbar/api/internal/domain/agent"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/app/usecase/provider"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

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
