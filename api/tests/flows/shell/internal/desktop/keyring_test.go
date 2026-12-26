package desktop_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/desktop"
)

func keyringStub(
	t *testing.T,
	script string,
) (
	binary string,
	dir string,
) {
	t.Helper()
	dir = t.TempDir()
	binary = filepath.Join(dir, "keyring")
	require.NoError(t, os.WriteFile(binary, []byte("#!/bin/sh\ncd \"$(dirname \"$0\")\"\n"+script), 0o700))
	return binary, dir
}

func TestUnlockKeyringHandsTheDaemonAPasswordOnTheSandboxBus(t *testing.T) {
	binary, dir := keyringStub(t, "cat > password\necho \"$DBUS_SESSION_BUS_ADDRESS $HOME $*\" > seen\n")
	require.NoError(t, desktop.UnlockKeyring(context.Background(), binary, "unix:path=/sandbox", []string{"HOME=/sandbox-home"}))
	password, err := os.ReadFile(filepath.Join(dir, "password"))
	require.NoError(t, err)
	require.NotEmpty(t, password)
	seen, err := os.ReadFile(filepath.Join(dir, "seen"))
	require.NoError(t, err)
	require.Equal(t, "unix:path=/sandbox /sandbox-home --daemonize --unlock --components=secrets\n", string(seen))
}

func TestUnlockKeyringReportsWhatTheDaemonSaid(t *testing.T) {
	binary, _ := keyringStub(t, "echo 'no control directory' >&2\nexit 1\n")
	err := desktop.UnlockKeyring(context.Background(), binary, "unix:path=/sandbox", nil)
	require.ErrorContains(t, err, "no control directory")
}

func TestStoreSecretFilesTheValueTheWayTheAppLooksItUp(t *testing.T) {
	binary, dir := keyringStub(t, "cat > value\necho \"$DBUS_SESSION_BUS_ADDRESS $*\" > seen\n")
	require.NoError(t, desktop.StoreSecret(context.Background(), binary, "unix:path=/sandbox", nil, "hidden"))
	value, err := os.ReadFile(filepath.Join(dir, "value"))
	require.NoError(t, err)
	require.Equal(t, "hidden", string(value))
	seen, err := os.ReadFile(filepath.Join(dir, "seen"))
	require.NoError(t, err)
	require.Equal(t, "unix:path=/sandbox store --label=paired-before-update@crowbar-desktop service crowbar-desktop username paired-before-update target default application rust-keyring\n", string(seen))
}

func TestStoreSecretReportsWhatTheToolSaid(t *testing.T) {
	binary, _ := keyringStub(t, "echo 'no collection' >&2\nexit 1\n")
	err := desktop.StoreSecret(context.Background(), binary, "unix:path=/sandbox", nil, "hidden")
	require.ErrorContains(t, err, "no collection")
}
