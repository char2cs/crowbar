package apiserve_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiserve"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/connfix"
)

func TestApiservePushWithoutConnection(t *testing.T) {
	_, ok, err := apiserve.NewPush(connfix.NewConns()).Push(context.Background(), "r1", "s", "/w", "hi")
	require.NoError(t, err)
	require.False(t, ok)
}

func TestApiservePushDispatchFailure(t *testing.T) {
	conns := connfix.NewConns()
	conns.Set("r1", connfix.NewFailingConn(t))
	_, ok, err := apiserve.NewPush(conns).Push(context.Background(), "r1", "s", "/w", "hi")
	require.True(t, ok)
	require.Error(t, err)
}
