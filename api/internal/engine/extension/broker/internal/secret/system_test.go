package secret_test

import (
	"errors"
	"log/slog"
	"os/exec"
	"runtime"
	"testing"

	"github.com/godbus/dbus/v5"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/secret"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/keychain"
)

func TestSystemBackendStores(t *testing.T) {
	backend := secret.NewSystem(map[string]string{}, nil)

	_, err := backend.Get("crowbar.ext.git.token")
	require.ErrorIs(t, err, keychain.ErrSecretMissing)
	require.ErrorIs(t, backend.Delete("crowbar.ext.git.token"), keychain.ErrSecretMissing)

	require.NoError(t, backend.Set("crowbar.ext.git.token", "v"))
	value, err := backend.Get("crowbar.ext.git.token")
	require.NoError(t, err)
	require.Equal(t, "v", value)
	require.NoError(t, backend.Delete("crowbar.ext.git.token"))
}

func TestSystemBackendFailures(t *testing.T) {
	missingLauncher := &exec.Error{Name: "dbus-launch", Err: exec.ErrNotFound}
	tests := []struct {
		name    string
		failure error
		want    error
	}{
		{name: "no dbus-launch and no address", failure: missingLauncher, want: keychain.ErrNoKeychain},
		{name: "no session bus", failure: errors.New("dbus: couldn't determine address of session bus"), want: keychain.ErrNoKeychain},
		{name: "no secret service", failure: reply("org.freedesktop.DBus.Error.ServiceUnknown", "The name is not activatable"), want: keychain.ErrNoKeychain},
		{name: "no owner of the service", failure: reply("org.freedesktop.DBus.Error.NameHasNoOwner", "Could not get owner of name"), want: keychain.ErrNoKeychain},
		{name: "no server", failure: reply("org.freedesktop.DBus.Error.NoServer"), want: keychain.ErrNoKeychain},
		{name: "no file", failure: reply("org.freedesktop.DBus.Error.FileNotFound", "gone"), want: keychain.ErrNoKeychain},
		{name: "no service file", failure: errors.New("The name org.freedesktop.secrets was not provided by any .service files"), want: keychain.ErrNoKeychain},
		{name: "locked", failure: errors.New("failed to unlock correct collection '/org/freedesktop/secrets/aliases/default'")},
		{name: "access denied", failure: reply("org.freedesktop.DBus.Error.AccessDenied", "Rejected send message")},
		{name: "timeout", failure: reply("org.freedesktop.DBus.Error.NoReply", "Did not receive a reply")},
		{name: "address set to a missing socket", failure: errors.New("dial unix /run/bus: connect: no such file or directory")},
		{name: "address set to a dead socket", failure: errors.New("dial unix /run/bus: connect: connection refused")},
		{name: "address set to nonsense", failure: errors.New("dbus: invalid bus address (no transport)")},
		{name: "dbus-launch that fails", failure: errors.New("exit status 1")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			backend := secret.NewSystem(map[string]string{}, tc.failure)

			_, getErr := backend.Get("k")
			setErr := backend.Set("k", "v")
			deleteErr := backend.Delete("k")
			requireClassified(t, tc.want, getErr, setErr, deleteErr)
		})
	}
}

func reply(
	name string,
	body ...any,
) error {
	return dbus.Error{Name: name, Body: body}
}

func requireClassified(
	t *testing.T,
	want error,
	failures ...error,
) {
	t.Helper()
	for _, err := range failures {
		require.Error(t, err)
		if want != nil {
			require.ErrorIs(t, err, want)
			continue
		}
		require.NotErrorIs(t, err, keychain.ErrNoKeychain)
		require.NotErrorIs(t, err, keychain.ErrSecretMissing)
	}
}

func TestVaultOverSystemKeychain(t *testing.T) {
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		t.Skip("keychain exists on macOS and Linux only")
	}
	vault, _ := secret.New(secret.System(), slog.New(slog.DiscardHandler))
	extension := "secret-real-test"
	err := vault.Set(extension, "token", "s3cret")
	if err != nil {
		require.ErrorContains(t, err, "no keychain on this host")
		t.Skip("no keychain on this host")
	}
	t.Cleanup(func() { require.NoError(t, vault.Delete(extension, "token")) })

	value, found, err := vault.Get(extension, "token")
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, "s3cret", value)
}
