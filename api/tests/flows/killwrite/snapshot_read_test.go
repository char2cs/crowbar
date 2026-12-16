package killwrite_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite"
)

func TestSnapshot_ReportsAnUnreadableTree(t *testing.T) {
	t.Parallel()
	require.ErrorIs(t, runPoint(t, killwrite.PointNewThread, flagBadTree), killwrite.ErrStatus)
}
