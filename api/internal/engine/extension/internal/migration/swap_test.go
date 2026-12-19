package migration_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/migration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func TestSwap_RestoreRefusesAnExtensionWithNothingToRollBack(t *testing.T) {
	swap := migration.Swap{Unpacker: bundle.NewUnpacker(t.TempDir(), nil, nil)}

	restored, err := swap.Restore(t.Context(), "absent")

	require.ErrorIs(t, err, model.ErrNotFound)
	require.False(t, restored)
}
