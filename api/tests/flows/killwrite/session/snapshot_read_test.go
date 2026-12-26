package session_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/serving"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/point"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/session"
)

func TestSnapshot_ReportsAnUnreadableTree(t *testing.T) {
	t.Parallel()
	require.ErrorIs(t, testkit.RunPoint(t, point.NewThread, serving.BadTree), session.ErrStatus)
}
