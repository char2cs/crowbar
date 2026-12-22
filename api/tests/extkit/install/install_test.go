package install_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
	"github.com/char2cs/crowbar/api/tests/extkit/install"
	"github.com/char2cs/crowbar/api/tests/extkit/session/cli"
)

func TestInstall(t *testing.T) {
	ctx, sess := crowbar.OpenSession(t)
	tests := []struct {
		name     string
		path     string
		wantCode int
	}{
		{name: "installed", path: "sample-1.0.0.crowbar-ext"},
		{name: "bad package", path: crowbar.BadPackage, wantCode: crowbar.BadCode},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			installed, err := install.Install(ctx, sess, tt.path)
			requireInstallOutcome(t, installed, err, tt.wantCode)
		})
	}
}

func TestListAndUninstall(t *testing.T) {
	ctx, sess := crowbar.OpenSession(t)
	held, err := install.List(ctx, sess)
	require.NoError(t, err)
	require.Equal(t, []install.Record{{ID: "sample", Version: "1.0.0", State: "installed"}}, held)
	gone, err := install.Uninstall(ctx, sess, "sample")
	require.NoError(t, err)
	require.Equal(t, "sample", gone.ID)
}

func requireInstallOutcome(
	t *testing.T,
	installed install.Record,
	err error,
	wantCode int,
) {
	t.Helper()
	if wantCode == 0 {
		require.NoError(t, err)
		require.Equal(t, "sample", installed.ID)
		return
	}
	var exit *cli.ExitError
	require.ErrorAs(t, err, &exit)
	require.Equal(t, wantCode, exit.Code)
}

func TestMain(m *testing.M) {
	crowbar.Main(m)
}
