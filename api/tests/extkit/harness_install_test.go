package extkit_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

func TestInstall(t *testing.T) {
	ctx, session := openSession(t)
	tests := []struct {
		name     string
		path     string
		wantCode int
	}{
		{name: "installed", path: "sample-1.0.0.crowbar-ext"},
		{name: "bad package", path: fakeBadPackage, wantCode: fakeBadCode},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			installed, err := session.Install(ctx, tt.path)
			requireInstallOutcome(t, installed, err, tt.wantCode)
		})
	}
}

func TestListAndUninstall(t *testing.T) {
	ctx, session := openSession(t)
	held, err := session.List(ctx)
	require.NoError(t, err)
	require.Equal(t, []extkit.HarnessInstalled{{ID: "sample", Version: "1.0.0", State: "installed"}}, held)
	gone, err := session.Uninstall(ctx, "sample")
	require.NoError(t, err)
	require.Equal(t, "sample", gone.ID)
}

func requireInstallOutcome(
	t *testing.T,
	installed extkit.HarnessInstalled,
	err error,
	wantCode int,
) {
	t.Helper()
	if wantCode == 0 {
		require.NoError(t, err)
		require.Equal(t, "sample", installed.ID)
		return
	}
	var exit *extkit.HarnessExitError
	require.ErrorAs(t, err, &exit)
	require.Equal(t, wantCode, exit.Code)
}
