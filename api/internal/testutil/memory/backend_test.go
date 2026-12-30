package memory_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	portstore "github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
	"github.com/char2cs/crowbar/api/internal/testutil/memory"
)

type row struct {
	key   string
	value int
}

func rowKey(
	held row,
) string {
	return held.key
}

func TestBackend(t *testing.T) {
	tests := []struct {
		name string
		act  func(t *testing.T, held *memory.Backend[row, string])
		want []row
	}{
		{name: "a saved row is found", act: func(
			t *testing.T,
			held *memory.Backend[row, string],
		) {
			t.Helper()
			require.NoError(t, held.Save(t.Context(), row{key: "a", value: 1}))
		}, want: []row{{key: "a", value: 1}}},
		{name: "a deleted row is gone", act: func(
			t *testing.T,
			held *memory.Backend[row, string],
		) {
			t.Helper()
			require.NoError(t, held.Save(t.Context(), row{key: "a"}))
			require.NoError(t, held.Delete(t.Context(), "a"))
		}},
		{name: "a transaction writes to the same rows", act: func(
			t *testing.T,
			held *memory.Backend[row, string],
		) {
			t.Helper()
			require.NoError(t, held.Atomically(t.Context(), func(tx portstore.Tx[row, string]) error {
				return tx.Save(t.Context(), row{key: "b", value: 2})
			}))
		}, want: []row{{key: "b", value: 2}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			held := memory.NewBackend(rowKey)

			tt.act(t, held)

			all, err := held.FindAll(t.Context())
			require.NoError(t, err)
			assert.ElementsMatch(t, tt.want, all)
			found, err := held.FindByKey(t.Context(), "absent")
			require.NoError(t, err)
			assert.Nil(t, found)
		})
	}
}
