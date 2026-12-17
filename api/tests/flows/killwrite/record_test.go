package killwrite_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite"
)

func TestRecord_PendingUntilItHasAPhase(t *testing.T) {
	require.True(t, killwrite.Record{}.Pending())
	require.False(t, killwrite.Record{Phase: "running"}.Pending())
}
