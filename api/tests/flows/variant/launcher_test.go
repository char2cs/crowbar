package variant_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func TestUnavailableLauncherSkipsTheCase(t *testing.T) {
	_, stop, err := variant.Unavailable(context.Background(), "unix:///x", engine.Home{})
	require.ErrorIs(t, err, variant.ErrSkipped)
	require.ErrorIs(t, err, variant.ErrNoShell)
	require.Nil(t, stop)
}
