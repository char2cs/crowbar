package permission_test

import (
	"testing"

	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/permission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type fakeSelectionCatalog struct {
	models  []string
	efforts map[string][]string
}

func (c fakeSelectionCatalog) Models(
	_ *spawn.AliasDescriptor,
) []string {
	return c.models
}

func (c fakeSelectionCatalog) Efforts(
	_ *spawn.AliasDescriptor,
	model string,
) []string {
	return c.efforts[model]
}

func TestSelectionResolverResolve(t *testing.T) {
	levels := &descriptor.PermissionSpec{Levels: map[string]descriptor.PermissionLevelSpec{"trusted": {}}}
	tests := []struct {
		name      string
		D         *spawn.AliasDescriptor
		catalog   fakeSelectionCatalog
		selection modelselection.Selection
		want      modelselection.Selection
	}{
		{
			name:      "known model and effort kept, level resolved",
			D:         &spawn.AliasDescriptor{PermissionLevels: levels},
			catalog:   fakeSelectionCatalog{models: []string{"m1"}, efforts: map[string][]string{"m1": {"high"}}},
			selection: modelselection.Selection{Model: "m1", Effort: "high", PermissionLevel: "guarded"},
			want:      modelselection.Selection{Model: "m1", Effort: "high", PermissionLevel: "trusted"},
		},
		{
			name:      "unknown model and effort dropped",
			D:         &spawn.AliasDescriptor{},
			catalog:   fakeSelectionCatalog{models: []string{"m1"}, efforts: map[string][]string{"": {"low"}}},
			selection: modelselection.Selection{Model: "gone", Effort: "high", PermissionLevel: "guarded"},
			want:      modelselection.Selection{PermissionLevel: "guarded"},
		},
		{
			name:      "discovered catalogue accepts what it has not listed yet",
			D:         &spawn.AliasDescriptor{Model: &descriptor.ModelSpec{Discover: &descriptor.ModelDiscoverSpec{}}},
			catalog:   fakeSelectionCatalog{},
			selection: modelselection.Selection{Model: "fresh", Effort: "max"},
			want:      modelselection.Selection{Model: "fresh", Effort: "max"},
		},
		{
			name:      "nothing chosen stays empty",
			D:         &spawn.AliasDescriptor{},
			catalog:   fakeSelectionCatalog{models: []string{"m1"}},
			selection: modelselection.Selection{},
			want:      modelselection.Selection{},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resolver := permission.NewSelectionResolver(tc.catalog, permission.NewLevels(permissionLadder()))
			require.Equal(t, tc.want, resolver.Resolve(tc.D, tc.selection))
		})
	}
}
