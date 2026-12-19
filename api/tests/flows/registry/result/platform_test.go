package result_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/registry/result"
)

func TestPlatformValidate(t *testing.T) {
	tests := []struct {
		name     string
		platform result.Platform
		wantErr  error
	}{
		{name: "linux", platform: result.PlatformLinux},
		{name: "macos", platform: result.PlatformMacOS},
		{name: "windows", platform: "windows", wantErr: result.ErrUnknownPlatform},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.platform.Validate(), tc.wantErr)
		})
	}
}
