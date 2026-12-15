package extkit_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

func TestStartReadsReadyAddress(t *testing.T) {
	_, session := openSession(t)
	require.Contains(t, session.Engine().Address(), "unix://")
	require.Contains(t, session.Engine().Address(), "crowbar.sock")
}

func TestStartRefusesBinaryThatExitsEarly(t *testing.T) {
	home, err := extkit.NewHome(shortDir(t), homeEnvName)
	require.NoError(t, err)
	_, err = extkit.Start(context.Background(), "/bin/true", home)
	require.ErrorIs(t, err, extkit.ErrExitedEarly)
}
