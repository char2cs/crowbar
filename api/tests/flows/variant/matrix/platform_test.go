package matrix_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/registry/result"
	"github.com/char2cs/crowbar/api/tests/flows/variant/matrix"
)

func TestPlatformOf(t *testing.T) {
	tests := []struct {
		goos    string
		want    result.Platform
		wantErr error
	}{
		{goos: "linux", want: result.PlatformLinux},
		{goos: "darwin", want: result.PlatformMacOS},
		{goos: "freebsd", wantErr: result.ErrUnknownPlatform},
	}
	for _, tc := range tests {
		t.Run(tc.goos, func(t *testing.T) {
			got, err := matrix.PlatformOf(tc.goos)
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.want, got)
		})
	}
}
