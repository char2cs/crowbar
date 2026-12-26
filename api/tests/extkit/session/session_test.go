package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
	"github.com/char2cs/crowbar/api/tests/extkit/install"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/char2cs/crowbar/api/tests/extkit/session/config"
)

func TestSessionRestartKeepsHome(t *testing.T) {
	ctx, sess := crowbar.OpenSession(t)
	homeDir := sess.Home()
	first := sess.Engine()
	require.NoError(t, sess.Restart(ctx))
	require.NotSame(t, first, sess.Engine())
	require.Equal(t, homeDir, sess.Home())
	require.Equal(t, "sample-1.0.0.crowbar-ext", sess.Package())
	_, err := sess.Status(ctx, "sample")
	require.NoError(t, err)
}

func TestOpenRefusesMissingBinary(t *testing.T) {
	_, err := session.Open(context.Background(), config.Config{Binary: "/nonexistent/crowbar"}, crowbar.ShortDir(t))
	require.Error(t, err)
}

func TestSessionRoundTrip(t *testing.T) {
	ctx, sess := crowbar.OpenSession(t)
	installed, err := install.Install(ctx, sess, "sample-1.0.0.crowbar-ext")
	require.NoError(t, err)
	require.Equal(t, install.Record{ID: "sample", Version: "1.0.0", State: "installed"}, installed)
	require.NoError(t, sess.Enable(ctx, installed.ID))
	value, err := sess.Act(ctx, installed.ID, session.Action{ID: "ping", Origin: session.OriginUser})
	require.NoError(t, err)
	require.Equal(t, "did-ping", value)
}

func TestMain(m *testing.M) {
	crowbar.Main(m)
}
