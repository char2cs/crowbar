package engine_test

import (
	"context"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
	"github.com/char2cs/crowbar/api/tests/extkit/session/config"
	"github.com/char2cs/crowbar/api/tests/extkit/session/engine"
)

func TestStartReadsReadyAddress(t *testing.T) {
	_, sess := crowbar.OpenSession(t)
	require.Contains(t, sess.Engine().Address(), "unix://")
	require.Contains(t, sess.Engine().Address(), "crowbar.sock")
}

func TestStartRefusesBinaryThatExitsEarly(t *testing.T) {
	homeDir, err := config.NewHome(crowbar.ShortDir(t), crowbar.HomeEnvName)
	require.NoError(t, err)
	quits, err := exec.LookPath("true")
	require.NoError(t, err)
	_, err = engine.Start(context.Background(), quits, homeDir)
	require.ErrorIs(t, err, engine.ErrExitedEarly)
}
