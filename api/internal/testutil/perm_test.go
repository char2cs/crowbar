package testutil

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRequirePermissionEnforcement_PermissionsAreEnforcedWhenItReturns(t *testing.T) {
	RequirePermissionEnforcement(t)
	path := filepath.Join(t.TempDir(), "locked")
	require.NoError(t, os.WriteFile(path, []byte("x"), 0o000))

	_, err := os.ReadFile(path)

	require.ErrorIs(t, err, os.ErrPermission)
}
