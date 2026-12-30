package memory_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	portstore "github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
	"github.com/char2cs/crowbar/api/internal/testutil/memory"
)

func TestBackendTransaction_HasNoNativeHandle(t *testing.T) {
	err := memory.NewBackend(rowKey).Atomically(t.Context(), func(tx portstore.Tx[row, string]) error {
		assert.Nil(t, tx.Native())
		return nil
	})

	require.NoError(t, err)
}
