package slash_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/providerview"
	"github.com/char2cs/crowbar/api/internal/app/usecase/provider/slash"
	folderplace "github.com/char2cs/crowbar/api/internal/domain/folder/place"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

var errEngine = errors.New("engine failed")

type fakeEngine struct {
	catalog agent.SlashCatalog
	err     error
	roots   []string
}

func (f *fakeEngine) PlaceSlashCatalog(
	_ context.Context,
	providerID string,
	root string,
) (
	catalog agent.SlashCatalog,
	err error,
) {
	f.roots = append(f.roots, providerID+" "+root)
	return f.catalog, f.err
}

type fakePlaces struct {
	err error
}

func (f fakePlaces) Place(
	_ context.Context,
	threadID string,
) (
	place folderplace.Place,
	err error,
) {
	return folderplace.Place{Root: "/branch/" + threadID}, f.err
}

func (f fakePlaces) SpacePlace(
	_ context.Context,
	space string,
) (
	place folderplace.Place,
	err error,
) {
	return folderplace.Place{Root: "/space/" + space}, f.err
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
		want    providerview.SlashCatalogView
	}{
		{
			name:    "carries every item field",
			catalog: withItem,
			want: providerview.SlashCatalogView{
				ProviderID: "claude", Completeness: "complete", Warnings: []string{"slow"},
				Items: []providerview.SlashItemView{{
					ID: "compact", Kind: "builtin", Label: "/compact", Description: "d",
					InsertText: "/compact ", Source: "builtin", Terminal: true,
				}},
			},
		},
		{
			name:    "an empty catalogue keeps its lists",
			catalog: agent.SlashCatalog{ProviderID: "codex"},
			want: providerview.SlashCatalogView{
				ProviderID: "codex", Items: []providerview.SlashItemView{}, Warnings: []string{},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := slash.New(&fakeEngine{catalog: tc.catalog}, fakePlaces{}).SlashCatalog(t.Context(), "thread")

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestSlashCatalogRefusesAMissingThread(t *testing.T) {
	t.Parallel()

	_, err := slash.New(&fakeEngine{}, fakePlaces{}).SlashCatalog(t.Context(), "")

	assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
}

func TestEngineErrorsAreWrapped(t *testing.T) {
	t.Parallel()

	_, err := slash.New(&fakeEngine{err: errEngine}, fakePlaces{}).SlashCatalog(t.Context(), "thread")

	require.ErrorIs(t, err, errEngine)
}

func TestPlaceCatalogsReadTheCheckoutOfThePlace(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		read func(slash.Slash, context.Context, string, string) (providerview.SlashCatalogView, error)
		id   string
		want string
	}{
		{"a space", slash.Slash.SpaceCatalog, "s1", "claude /space/s1"},
		{"a thread's checkout", slash.Slash.CheckoutCatalog, "t1", "claude /branch/t1"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			engine := &fakeEngine{catalog: agent.SlashCatalog{ProviderID: "claude", Completeness: "declared"}}

			got, err := tc.read(slash.New(engine, fakePlaces{}), t.Context(), tc.id, "claude")

			require.NoError(t, err)
			assert.Equal(t, "declared", got.Completeness)
			assert.Equal(t, []string{tc.want}, engine.roots)
		})
	}
}

func TestPlaceCatalogsRefuseWhatTheyCannotRead(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		service  slash.Slash
		provider string
	}{
		{"no provider named", slash.New(&fakeEngine{}, fakePlaces{}), ""},
		{"an unknown place", slash.New(&fakeEngine{}, fakePlaces{err: errEngine}), "claude"},
		{"an engine that fails", slash.New(&fakeEngine{err: errEngine}, fakePlaces{}), "claude"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := tc.service.SpaceCatalog(t.Context(), "s1", tc.provider)

			require.Error(t, err)
		})
	}
}
