package secret_test

import (
	"errors"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/secret"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/rejection"
)

func TestSystemBackendStores(t *testing.T) {
	backend := secret.NewSystem(map[string]string{}, nil)

	_, err := backend.Get("crowbar.ext.git.token")
	require.ErrorIs(t, err, rejection.ErrSecretMissing)
	require.ErrorIs(t, backend.Delete("crowbar.ext.git.token"), rejection.ErrSecretMissing)

	require.NoError(t, backend.Set("crowbar.ext.git.token", "v"))
	value, err := backend.Get("crowbar.ext.git.token")
	require.NoError(t, err)
	require.Equal(t, "v", value)
	require.NoError(t, backend.Delete("crowbar.ext.git.token"))
}

func TestSystemBackendFailures(t *testing.T) {
	tests := []struct {
		name    string
		failure error
		want    error
	}{
		{
			name:    "no session bus",
			failure: errors.New("dbus: couldn't determine address of session bus"),
			want:    rejection.ErrNoKeychain,
		},
		{
			name:    "no secret service",
			failure: errors.New("org.freedesktop.DBus.Error.ServiceUnknown"),
			want:    rejection.ErrNoKeychain,
		},
		{
			name:    "no service file",
			failure: errors.New("The name org.freedesktop.secrets was not provided by any .service files"),
			want:    rejection.ErrNoKeychain,
		},
		{name: "other", failure: errors.New("locked")},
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
		require.NotErrorIs(t, err, rejection.ErrNoKeychain)
		require.NotErrorIs(t, err, rejection.ErrSecretMissing)
	}
}

func TestVaultOverSystemKeychain(t *testing.T) {
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		t.Skip("keychain exists on macOS and Linux only")
	}
	vault := secret.New(secret.System())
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
