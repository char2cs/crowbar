package secret_test

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension/notice"
	"github.com/char2cs/crowbar/api/internal/domain/problem"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/secret"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/keychain"
)

type fakeBackend struct {
	items  map[string]string
	fail   error
	kept   string
	keptAs error
}

func newFakeBackend() *fakeBackend {
	return &fakeBackend{items: map[string]string{}}
}

func (f *fakeBackend) Get(
	key string,
) (
	value string,
	err error,
) {
	if f.fail != nil {
		return "", f.fail
	}
	value, ok := f.items[key]
	if !ok {
		return "", keychain.ErrSecretMissing
	}
	return value, nil
}

func (f *fakeBackend) Set(
	key string,
	value string,
) error {
	if f.fail != nil {
		return f.fail
	}
	f.items[key] = value
	return nil
}

func (f *fakeBackend) Delete(key string) error {
	if f.fail != nil {
		return f.fail
	}
	if key == f.kept {
		return cmp.Or(f.keptAs, errors.New("refused"))
	}
	if _, ok := f.items[key]; !ok {
		return keychain.ErrSecretMissing
	}
	delete(f.items, key)
	return nil
}

func TestVaultRoundTrip(t *testing.T) {
	backend := newFakeBackend()
	vault, _ := secret.New(backend, quiet())

	require.NoError(t, vault.Set("git", "token", "s3cret"))
	require.Equal(t, map[string]string{"crowbar.ext.git.token": "s3cret", "crowbar.ext.git": "token"}, backend.items)

	value, found, err := vault.Get("git", "token")
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, "s3cret", value)

	require.NoError(t, vault.Delete("git", "token"))
	require.Empty(t, backend.items)
}

func TestVaultMissingItem(t *testing.T) {
	vault, _ := secret.New(newFakeBackend(), quiet())

	value, found, err := vault.Get("git", "absent")
	require.NoError(t, err)
	require.False(t, found)
	require.Empty(t, value)
	require.NoError(t, vault.Delete("git", "absent"))
}

func TestVaultIsolatesExtensions(t *testing.T) {
	vault, _ := secret.New(newFakeBackend(), quiet())
	require.NoError(t, vault.Set("git", "token", "one"))

	_, found, err := vault.Get("other", "token")
	require.NoError(t, err)
	require.False(t, found)
}

func TestVaultRejectsInvalidNames(t *testing.T) {
	tests := []struct {
		name   string
		secret string
	}{
		{name: "empty", secret: ""},
		{name: "dot", secret: "a.b"},
		{name: "slash", secret: "a/b"},
		{name: "space", secret: "a b"},
		{name: "too long", secret: strings.Repeat("a", 129)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			backend := newFakeBackend()
			vault, _ := secret.New(backend, quiet())

			require.ErrorIs(t, vault.Set("git", tc.secret, "v"), fault.ErrInvalid)
			_, _, err := vault.Get("git", tc.secret)
			require.ErrorIs(t, err, fault.ErrInvalid)
			require.ErrorIs(t, vault.Delete("git", tc.secret), fault.ErrInvalid)
			require.Empty(t, backend.items)
		})
	}
}

func TestVaultBackendFailures(t *testing.T) {
	tests := []struct {
		name    string
		failure error
		check   func(t *testing.T, failures ...error)
	}{
		{name: "no keychain", failure: keychain.ErrNoKeychain, check: requireUnavailable},
		{name: "a locked keyring", failure: errors.New("locked"), check: requireLocked},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			backend := newFakeBackend()
			backend.fail = tc.failure
			vault, _ := secret.New(backend, quiet())
			_, _, getErr := vault.Get("git", "token")
			setErr := vault.Set("git", "token", "hunter2")
			deleteErr := vault.Delete("git", "token")

			requireNoSecretLeak(t, getErr, setErr, deleteErr)
			tc.check(t, getErr, setErr, deleteErr)
		})
	}
}

func requireNoSecretLeak(
	t *testing.T,
	failures ...error,
) {
	t.Helper()
	for _, err := range failures {
		require.Error(t, err)
		require.NotContains(t, err.Error(), "hunter2")
	}
}

func requireLocked(
	t *testing.T,
	failures ...error,
) {
	t.Helper()
	for _, err := range failures {
		require.NotErrorIs(t, err, fault.ErrUnavailable)
		var reason fault.Failed
		require.ErrorAs(t, err, &reason)
		require.Equal(t, "the system keyring could not be opened; unlock it and try again", reason.Reason)
	}
}

func requireUnavailable(
	t *testing.T,
	failures ...error,
) {
	t.Helper()
	for _, err := range failures {
		require.ErrorIs(t, err, fault.ErrUnavailable)
		var reason fault.Unavailable
		require.ErrorAs(t, err, &reason)
		require.Equal(t, "no keychain on this host", reason.Reason)
	}
}

func FuzzVaultName(f *testing.F) {
	for _, seed := range []string{"token", "", "a.b", "../x", "a\x00b", "git.token"} {
		f.Add(seed)
	}
	f.Fuzz(checkFuzzName)
}

func checkFuzzName(
	t *testing.T,
	name string,
) {
	backend := newFakeBackend()
	vault, _ := secret.New(backend, quiet())

	err := vault.Set("git", name, "v")
	if err != nil {
		require.ErrorIs(t, err, fault.ErrInvalid)
		require.Empty(t, backend.items)
		return
	}
	require.Equal(t, map[string]string{"crowbar.ext.git." + name: "v", "crowbar.ext.git": name}, backend.items)
	require.NotContains(t, name, ".")
	value, found, err := vault.Get("git", name)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, "v", value)
}

func TestVaultPurgeDeletesEveryItemOfOneExtension(t *testing.T) {
	backend := newFakeBackend()
	vault, purger := secret.New(backend, quiet())
	require.NoError(t, vault.Set("git", "token", "one"))
	require.NoError(t, vault.Set("git", "other", "two"))
	require.NoError(t, vault.Set("git", "token", "again"))
	require.NoError(t, vault.Set("keep", "token", "three"))
	require.NoError(t, vault.Delete("git", "other"))
	require.NoError(t, vault.Set("git", "other", "back"))

	require.NoError(t, purger.Purge(context.Background(), "git"))

	_, found, err := vault.Get("git", "token")
	require.NoError(t, err)
	require.False(t, found)
	_, found, err = vault.Get("git", "other")
	require.NoError(t, err)
	require.False(t, found)
	require.Equal(t, map[string]string{
		"crowbar.ext.keep.token": "three",
		"crowbar.ext.keep":       "token",
	}, backend.items)
}

func TestVaultPurgeWithoutItemsOrKeychain(t *testing.T) {
	tests := []struct {
		name     string
		fail     error
		warnings int
	}{
		{name: "no items", fail: nil},
		{name: "no keychain", fail: keychain.ErrNoKeychain, warnings: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			backend := newFakeBackend()
			backend.fail = tc.fail
			var logged bytes.Buffer
			_, purger := secret.New(backend, slog.New(slog.NewTextHandler(&logged, nil)))

			require.NoError(t, purger.Purge(context.Background(), "git"))

			require.Equal(t, tc.warnings, strings.Count(logged.String(), "level=WARN"))
			require.Equal(t, tc.warnings, strings.Count(logged.String(), "extension=git"))
			require.Equal(t, tc.warnings, strings.Count(logged.String(), "keychain could not be checked"))
		})
	}
}

func TestVaultPurgeReportsARefusingKeychain(t *testing.T) {
	tests := []struct {
		name   string
		refuse func(backend *fakeBackend)
	}{
		{name: "every call refused", refuse: func(backend *fakeBackend) {
			backend.fail = errors.New("locked")
		}},
		{name: "only removing an item refused", refuse: func(backend *fakeBackend) {
			backend.kept = "crowbar.ext.git.token"
		}},
		{name: "a keychain lost after the index was read", refuse: func(backend *fakeBackend) {
			backend.kept = "crowbar.ext.git.token"
			backend.keptAs = keychain.ErrNoKeychain
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			backend := newFakeBackend()
			vault, purger := secret.New(backend, quiet())
			require.NoError(t, vault.Set("git", "token", "one"))
			tc.refuse(backend)

			err := purger.Purge(context.Background(), "git")

			var remain notice.SecretsRemain
			require.ErrorAs(t, err, &remain)
			require.Equal(t, problem.Locked, problem.CodeOf(err))
			require.Equal(t, "git was removed, but its saved passwords and keys could not be erased: the system keyring could not be opened. "+
				"Unlock it and delete the entries starting crowbar.ext.git", problem.Of(err).Message)

			require.Equal(t, "token", backend.items["crowbar.ext.git"])
		})
	}
}

func quiet() *slog.Logger {
	return slog.New(slog.DiscardHandler)
}

func TestAvailable(t *testing.T) {
	tests := []struct {
		name    string
		backend *fakeBackend
		want    bool
	}{
		{name: "a keychain without the probe item", backend: newFakeBackend(), want: true},
		{name: "a keychain that holds it", backend: &fakeBackend{items: map[string]string{"crowbar.probe": "x"}}, want: true},
		{name: "no keychain", backend: &fakeBackend{fail: keychain.ErrNoKeychain}},
		{name: "a locked keyring is still a keychain", backend: &fakeBackend{fail: errors.New("the keychain is locked")}, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			vault, _ := secret.New(tt.backend, quiet())

			available, err := vault.Available()

			require.NoError(t, err)
			require.Equal(t, tt.want, available)
		})
	}
}
