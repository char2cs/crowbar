package legacyworld

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestOpener_OpenHandsBackItsSession(t *testing.T) {
	session, err := opener[string]{session: "the session"}.Open(context.Background(), testutil.FixtureHome(t))

	require.NoError(t, err)
	assert.Equal(t, "the session", session)
}
