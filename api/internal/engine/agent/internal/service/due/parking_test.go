package due_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/due"
)

func TestParking_AFailedDismissIsWrappedWithItsThread(t *testing.T) {
	ops := &fakeParkedOperations{dismissErr: errors.New("db down")}

	err := due.NewParkedReports(ops).Restarted(t.Context(), "t9")

	require.ErrorContains(t, err, "t9")
}
