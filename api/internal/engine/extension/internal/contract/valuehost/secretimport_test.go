package valuehost_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/valuehost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/keychain"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const secretName = "token"

func (h *harness) secrets(
	grants grantBook,
) (
	secrets *valuehost.Secretimport,
) {
	return valuehost.NewSecretimport(importOwner, h.gate(grants), h.broker)
}

func TestSecretImportStoresOnlyItsOwnNames(t *testing.T) {
	items := map[string]string{}
	h := newHarness(t, http.DefaultClient, memoryVault{items: items})
	secrets := h.secrets(grantBook{"secret": nil})

	missing, err := secrets.Get(h.ctx(), secretName)
	require.NoError(t, err)
	require.Equal(t, witabi.Result[*string, wittypes.Error]{}, missing)
	set, err := secrets.Set(h.ctx(), secretName, "s3cret")
	require.NoError(t, err)
	require.False(t, set.Failed)
	require.Equal(t, map[string]string{"crowbar.ext.ext-a.token": "s3cret", "crowbar.ext.ext-a": "token"}, items)
	got, err := secrets.Get(h.ctx(), secretName)
	require.NoError(t, err)
	require.Equal(t, "s3cret", *got.Ok)
	deleted, err := secrets.Delete(h.ctx(), secretName)
	require.NoError(t, err)
	require.False(t, deleted.Failed)
	require.Empty(t, items)
}

func TestSecretImportChecksTheGrantFirst(t *testing.T) {
	tests := []struct {
		name       string
		grants     grantBook
		want       wittypes.Error
		wantLeases int
	}{
		{name: "not listed", grants: grantBook{}, want: refused(notListed)},
		{name: "needs approval", grants: grantBook{"secret": needsApproval("secret")}, want: needsApprovalWire("secret"), wantLeases: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			items := map[string]string{}
			h := newHarness(t, http.DefaultClient, memoryVault{items: items})
			secrets := h.secrets(tt.grants)

			got, err := secrets.Get(h.ctx(), secretName)
			require.NoError(t, err)
			set, err := secrets.Set(h.ctx(), secretName, "x")
			require.NoError(t, err)
			deleted, err := secrets.Delete(h.ctx(), secretName)
			require.NoError(t, err)

			require.Equal(t, tt.want, got.Err)
			require.Equal(t, tt.want, set.Err)
			require.Equal(t, tt.want, deleted.Err)
			require.Empty(t, items)
			require.Len(t, h.leases.traces, tt.wantLeases*3)
		})
	}
}

func TestSecretImportAnswersUnavailableWithoutAKeychain(t *testing.T) {
	h := newHarness(t, http.DefaultClient, memoryVault{err: keychain.ErrNoKeychain})
	secrets := h.secrets(grantBook{"secret": nil})

	got, err := secrets.Get(h.ctx(), secretName)

	require.NoError(t, err)
	require.Equal(t, wittypes.ErrorUnavailable{Value: "no keychain on this host"}, got.Err)
}
