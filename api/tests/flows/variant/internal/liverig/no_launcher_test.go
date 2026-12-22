package liverig_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/liverig"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
)

func TestNoLauncherSkipsTheCaseBecauseThereIsNoShell(t *testing.T) {
	_, stop, err := liverig.NoLauncher(context.Background(), nil, sandbox.Home{})
	require.ErrorIs(t, err, verdict.ErrSkipped)
	require.ErrorIs(t, err, desk.ErrNoShell)
	require.Nil(t, stop)
}
