package backup

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRoom(t *testing.T) {
	tests := []struct {
		name    string
		size    int64
		free    uint64
		probe   error
		wantErr error
	}{
		{name: "exactly the headroom", size: 10, free: 10 + headroom},
		{name: "one byte short", size: 10, free: 10 + headroom - 1, wantErr: errInsufficientDisk},
		{name: "a negative size needs only the headroom", size: -5, free: headroom},
		{name: "a failing probe", size: 1, probe: errors.New("statfs"), wantErr: errors.New("statfs")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			free := func(string) (uint64, error) { return tc.free, tc.probe }

			got, err := Room("/home", tc.size, free)

			if tc.wantErr == nil {
				require.NoError(t, err)
				assert.Equal(t, tc.free, got)
				return
			}
			require.Error(t, err)
			if tc.probe == nil {
				assert.ErrorIs(t, err, tc.wantErr)
				return
			}
			assert.ErrorIs(t, err, tc.probe)
		})
	}
}
