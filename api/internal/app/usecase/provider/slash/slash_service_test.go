package slash_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/providerview"
	"github.com/char2cs/crowbar/api/internal/app/usecase/provider/slash"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

var errEngine = errors.New("engine failed")

type fakeEngine struct {
	catalog agent.SlashCatalog
	err     error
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

			got, err := slash.New(&fakeEngine{catalog: tc.catalog}).SlashCatalog(t.Context(), "thread")

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestSlashCatalogRefusesAMissingThread(t *testing.T) {
	t.Parallel()

	_, err := slash.New(&fakeEngine{}).SlashCatalog(t.Context(), "")

	assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
}

func TestEngineErrorsAreWrapped(t *testing.T) {
	t.Parallel()

	_, err := slash.New(&fakeEngine{err: errEngine}).SlashCatalog(t.Context(), "thread")

	require.ErrorIs(t, err, errEngine)
}
