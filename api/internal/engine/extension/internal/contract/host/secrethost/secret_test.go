package secrethost_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/secrethost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/rejection"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const secretName = "token"

func TestSecretImportStoresOnlyItsOwnNames(t *testing.T) {
	items := map[string]string{}
	h := NewHarness(t, http.DefaultClient, memoryVault{Items: items})
	secrets := secretsOf(h, grantBook{"secret": nil})

	missing, err := secrets.Get(h.Ctx(), secretName)
	require.NoError(t, err)
	require.Equal(t, runtime.Result[*string, runtime.Error]{}, missing)
	set, err := secrets.Set(h.Ctx(), secretName, "s3cret")
	require.NoError(t, err)
	require.False(t, set.Failed)
	require.Equal(t, map[string]string{"crowbar.ext.ext-a.token": "s3cret", "crowbar.ext.ext-a": "token"}, items)
	got, err := secrets.Get(h.Ctx(), secretName)
	require.NoError(t, err)
	require.Equal(t, "s3cret", *got.Ok)
	deleted, err := secrets.Delete(h.Ctx(), secretName)
	require.NoError(t, err)
	require.False(t, deleted.Failed)
	require.Empty(t, items)
}

func TestSecretImportChecksTheGrantFirst(t *testing.T) {
	tests := []struct {
		name       string
		grants     grantBook
		want       runtime.Error
		wantLeases int
	}{
		{name: "not listed", grants: grantBook{}, want: Refused(NotListed)},
		{name: "needs approval", grants: grantBook{"secret": NeedsApproval("secret")}, want: NeedsApprovalWire("secret"), wantLeases: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			items := map[string]string{}
			h := NewHarness(t, http.DefaultClient, memoryVault{Items: items})
			secrets := secretsOf(h, tt.grants)

			got, err := secrets.Get(h.Ctx(), secretName)
			require.NoError(t, err)
			set, err := secrets.Set(h.Ctx(), secretName, "x")
			require.NoError(t, err)
			deleted, err := secrets.Delete(h.Ctx(), secretName)
			require.NoError(t, err)

			require.Equal(t, tt.want, got.Err)
			require.Equal(t, tt.want, set.Err)
			require.Equal(t, tt.want, deleted.Err)
			require.Empty(t, items)
			require.Len(t, h.Leases.Traces, tt.wantLeases*3)
		})
	}
}

func TestSecretImportAnswersUnavailableWithoutAKeychain(t *testing.T) {
	h := NewHarness(t, http.DefaultClient, memoryVault{Err: rejection.ErrNoKeychain})
	secrets := secretsOf(h, grantBook{"secret": nil})

	got, err := secrets.Get(h.Ctx(), secretName)

	require.NoError(t, err)
	require.Equal(t, runtime.ErrorUnavailable{Value: "no keychain on this host"}, got.Err)
}

func secretsOf(
	h *harness,
	grants grantBook,
) (
	secrets secrethost.Secret,
) {
	return secrethost.New(ImportOwner, h.Gate(grants), h.Broker)
}
