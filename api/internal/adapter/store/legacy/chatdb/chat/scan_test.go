package chat_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat"
)

func TestScanCells_Width(t *testing.T) {
	cases := map[string]struct {
		width   int
		wantErr bool
	}{
		"matching":   {4, false},
		"too narrow": {2, true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			c, err := chat.ScanCells(rowOf(t, "a", "b", "c", "d"), tc.width, keep)
			if tc.wantErr {
				require.Error(t, err)
				assert.Nil(t, c)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, "a", c.Str())
		})
	}
}
