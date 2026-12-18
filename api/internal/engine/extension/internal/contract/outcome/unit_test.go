package outcome_test

import (
	"net/http"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/gate/gatetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func TestUnitResultsReportSuccessAndFailure(t *testing.T) {
	tests := []struct {
		name string
		path func(h *gatetest.Harness) string
		want bool
	}{
		{name: "inside the space", path: spaceChild},
		{name: "outside the roots", path: homeChild, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := gatetest.NewHarness(t, http.DefaultClient, gatetest.MemoryVault{})

			result, err := h.Files(gatetest.GrantBook{gatetest.CapabilityReadWrite: nil}).Mkdir(h.Ctx(), tt.path(h))

			require.NoError(t, err)
			require.Equal(t, tt.want, result.Failed)
			require.Equal(t, tt.want, result.Err != nil)
			require.Equal(t, runtime.Unit{}, result.Ok)
		})
	}
}

func spaceChild(
	h *gatetest.Harness,
) (
	path string,
) {
	return filepath.Join(h.Space, "child")
}

func homeChild(
	h *gatetest.Harness,
) (
	path string,
) {
	return filepath.Join(h.Home, "child")
}
