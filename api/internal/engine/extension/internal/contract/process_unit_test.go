package contract_test

import (
	"net/http"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
)

func TestUnitResultsReportSuccessAndFailure(t *testing.T) {
	tests := []struct {
		name string
		path func(h *harness) string
		want bool
	}{
		{name: "inside the space", path: spaceChild},
		{name: "outside the roots", path: homeChild, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newHarness(t, http.DefaultClient, memoryVault{})

			result, err := h.files(grantBook{capabilityReadWrite: nil}).Mkdir(h.ctx(), tt.path(h))

			require.NoError(t, err)
			require.Equal(t, tt.want, result.Failed)
			require.Equal(t, tt.want, result.Err != nil)
			require.Equal(t, witabi.Unit{}, result.Ok)
		})
	}
}

func spaceChild(
	h *harness,
) (
	path string,
) {
	return filepath.Join(h.space, "child")
}

func homeChild(
	h *harness,
) (
	path string,
) {
	return filepath.Join(h.home, "child")
}
