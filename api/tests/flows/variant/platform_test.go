package variant_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/registry"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func TestPlatformOf(t *testing.T) {
	tests := []struct {
		goos    string
		want    registry.Platform
		wantErr error
	}{
		{goos: "linux", want: registry.PlatformLinux},
		{goos: "darwin", want: registry.PlatformMacOS},
		{goos: "freebsd", wantErr: registry.ErrUnknownPlatform},
	}
	for _, tc := range tests {
		t.Run(tc.goos, func(t *testing.T) {
			got, err := variant.PlatformOf(tc.goos)
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.want, got)
		})
	}
}
