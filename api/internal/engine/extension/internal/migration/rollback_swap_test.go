package migration_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/migration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func TestSwap_RestoreRefusesAnExtensionWithNothingToRollBack(t *testing.T) {
	cases := []struct {
		name string
		held []registry.Record
	}{
		{name: "absent"},
		{name: "a first install", held: []registry.Record{{ID: demoID}}},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			swap := migration.NewSwap(bundle.NewUnpacker(t.TempDir(), nil, nil, nil), installed(t, tt.held...))

			restored, err := swap.Restore(t.Context(), demoID)

			require.NoError(t, err)
			require.False(t, restored)
		})
	}
}
