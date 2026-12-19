package cells_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/cells"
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
			c, err := cells.ScanCells(rowOf(t, "a", "b", "c", "d"), tc.width)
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
