package backup

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type probe struct {
	free uint64
	err  error
}

func (p probe) freeBytes(
	string,
) (
	uint64,
	error,
) {
	return p.free, p.err
}

func TestRoom(t *testing.T) {
	statfs := errors.New("statfs")
	tests := []struct {
		name    string
		size    int64
		probe   probe
		wantErr error
	}{
		{name: "exactly the headroom", size: 10, probe: probe{free: 10 + headroom}},
		{name: "one byte short", size: 10, probe: probe{free: 10 + headroom - 1}, wantErr: errInsufficientDisk},
		{name: "a negative size needs only the headroom", size: -5, probe: probe{free: headroom}},
		{name: "a failing probe", size: 1, probe: probe{err: statfs}, wantErr: statfs},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Room("/home", tc.size, tc.probe.freeBytes)

			requireRoom(t, tc.probe.free, tc.wantErr, got, err)
		})
	}
}

func requireRoom(
	t *testing.T,
	free uint64,
	wantErr error,
	got uint64,
	err error,
) {
	t.Helper()
	if wantErr != nil {
		require.ErrorIs(t, err, wantErr)
		return
	}
	require.NoError(t, err)
	assert.Equal(t, free, got)
}
