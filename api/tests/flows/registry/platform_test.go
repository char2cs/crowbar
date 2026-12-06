package registry_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/registry"
)

func TestPlatformValidate(t *testing.T) {
	tests := []struct {
		name     string
		platform registry.Platform
		wantErr  error
	}{
		{name: "linux", platform: registry.PlatformLinux},
		{name: "macos", platform: registry.PlatformMacOS},
		{name: "windows", platform: "windows", wantErr: registry.ErrUnknownPlatform},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.platform.Validate(), tc.wantErr)
		})
	}
}
