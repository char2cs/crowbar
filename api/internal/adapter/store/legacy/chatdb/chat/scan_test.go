package chat_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat"
)

func TestScanCells_Width(t *testing.T) {
	cases := map[string]struct {
		width int
		check func(*testing.T, *chat.Row, error)
	}{
		"matching":   {4, requireRow},
		"too narrow": {2, requireRefused},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			cursor := rowOf(t, "a", "b", "c", "d")
			require.NoError(t, cursor.Err())
			c, err := chat.ScanCells(cursor, tc.width, keep)
			tc.check(t, c, err)
		})
	}
}

func requireRow(
	t *testing.T,
	c *chat.Row,
	err error,
) {
	t.Helper()
	require.NoError(t, err)
	assert.Equal(t, "a", c.Str())
}

func requireRefused(
	t *testing.T,
	c *chat.Row,
	err error,
) {
	t.Helper()
	require.Error(t, err)
	assert.Nil(t, c)
}
