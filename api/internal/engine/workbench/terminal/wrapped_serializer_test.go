package terminal_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWrappedSerializer_SnapshotCarriesTheScreen(t *testing.T) {
	engine := newEngine(t)
	id, first, attached := startShell(t, engine)
	first.send(t, map[string]any{"data": "echo persisted-$((9+1))\n"})
	first.awaitOutput(t, "persisted-10")
	require.NoError(t, first.Close())
	require.NoError(t, <-attached)

	second := newFakeConn()
	result := make(chan error, 1)
	go func() { result <- engine.Attach(context.Background(), id, second, second) }()

	second.awaitOutput(t, "persisted-10")
	require.NoError(t, second.Close())
	require.NoError(t, <-result)
	assert.True(t, engine.SessionExists(context.Background(), id))
}
