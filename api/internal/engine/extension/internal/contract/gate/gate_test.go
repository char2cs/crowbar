package gate_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/gate/gatetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func TestGateRequire(t *testing.T) {
	tests := []struct {
		name         string
		grants       gatetest.GrantBook
		capabilities []registry.Capability
		wantErr      string
		wantLeases   int
	}{
		{name: "approved", grants: gatetest.GrantBook{"fs:read": nil}, capabilities: []registry.Capability{"fs:read"}},
		{name: "any one approved is enough", grants: gatetest.GrantBook{"fs:read-write": gatetest.NeedsApproval("fs:read-write"), "fs:read": nil}, capabilities: []registry.Capability{"fs:read", "fs:read-write"}},
		{name: "not listed is refused and leaves leases alone", grants: gatetest.GrantBook{}, capabilities: []registry.Capability{"fs:read"}, wantErr: "refused"},
		{name: "missing grant fails the call's leases", grants: gatetest.GrantBook{"fs:read": gatetest.NeedsApproval("fs:read")}, capabilities: []registry.Capability{"fs:read"}, wantErr: "needs approval", wantLeases: 1},
		{name: "needs approval outranks refused", grants: gatetest.GrantBook{"fs:read-write": gatetest.NeedsApproval("fs:read-write")}, capabilities: []registry.Capability{"fs:read", "fs:read-write"}, wantErr: "needs approval", wantLeases: 1},
		{name: "needs approval is kept when a later grant is refused", grants: gatetest.GrantBook{"fs:read": gatetest.NeedsApproval("fs:read")}, capabilities: []registry.Capability{"fs:read", "fs:read-write"}, wantErr: "needs approval", wantLeases: 1},
		{name: "store failure is not a denial", grants: gatetest.GrantBook{"fs:read": errors.New("store down")}, capabilities: []registry.Capability{"fs:read"}, wantErr: "store down"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := gatetest.NewHarness(t, http.DefaultClient, gatetest.MemoryVault{})

			call, err := h.Gate(tt.grants).Require(h.Ctx(), tt.capabilities...)

			requireGateOutcome(t, err, tt.wantErr)
			require.Equal(t, h.Space, call.SpaceRoot)
			require.Equal(t, repeatTrace(tt.wantLeases), h.Leases.Traces)
		})
	}
}

func requireGateOutcome(
	t *testing.T,
	err error,
	want string,
) {
	t.Helper()
	if want == "" {
		require.NoError(t, err)
		return
	}
	require.ErrorContains(t, err, want)
}

func repeatTrace(
	count int,
) (
	traces []domain.TraceID,
) {
	for range count {
		traces = append(traces, gatetest.ImportTrace)
	}
	return traces
}

func TestGateRequireKeepsTheDenialWhenLeasesFail(t *testing.T) {
	h := gatetest.NewHarness(t, http.DefaultClient, gatetest.MemoryVault{})
	h.Leases.Err = errors.New("lease store down")

	_, err := h.Gate(gatetest.GrantBook{"secret": gatetest.NeedsApproval("secret")}).Require(h.Ctx(), "secret")

	require.ErrorIs(t, err, verdict.ErrNeedsApproval)
	require.ErrorContains(t, err, "lease store down")
}

func TestGateRequireRefusesAnUnboundContext(t *testing.T) {
	h := gatetest.NewHarness(t, http.DefaultClient, gatetest.MemoryVault{})

	_, err := h.Gate(gatetest.GrantBook{"secret": nil}).Require(context.Background(), "secret")

	require.ErrorIs(t, err, fault.ErrFailed)
	require.Empty(t, h.Leases.Traces)
}
