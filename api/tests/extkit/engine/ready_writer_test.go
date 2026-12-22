package engine_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/tests/extkit/engine"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
	"github.com/char2cs/crowbar/api/tests/extkit/home"
	"github.com/stretchr/testify/require"
)

func TestStartReadsReadyAddress(t *testing.T) {
	_, sess := crowbar.OpenSession(t)
	require.Contains(t, sess.Engine().Address(), "unix://")
	require.Contains(t, sess.Engine().Address(), "crowbar.sock")
}

func TestStartRefusesBinaryThatExitsEarly(t *testing.T) {
	homeDir, err := home.NewHome(crowbar.ShortDir(t), crowbar.HomeEnvName)
	require.NoError(t, err)
	_, err = engine.Start(context.Background(), "/bin/true", homeDir)
	require.ErrorIs(t, err, engine.ErrExitedEarly)
}
