package terminal_test

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEngine_ShutdownWaitsForEveryReaper(t *testing.T) {
	engine := newEngine(t)
	exited := make(chan struct{})
	_, err := engine.CreateCommand(
		context.Background(), spaceFixtureID, t.TempDir(), []string{"/bin/cat"}, os.Environ(),
		closeOnExit(exited),
	)
	require.NoError(t, err)

	engine.Shutdown(context.Background())

	select {
	case <-exited:
	default:
		assert.Fail(t, "shutdown returned before the exit callback ran")
	}
}

func TestEngine_ShutdownIsRepeatable(t *testing.T) {
	engine := newEngine(t)

	engine.Shutdown(context.Background())
	engine.Shutdown(context.Background())

	assert.Empty(t, engine.ListSessions())
}

func TestEngine_FailedBirthReleasesTheReapTracker(t *testing.T) {
	engine := newEngine(t)
	_, err := engine.CreateCommand(
		context.Background(), spaceFixtureID, t.TempDir(), []string{"crowbar-no-such-binary"}, os.Environ(), nil,
	)
	require.Error(t, err)

	engine.Shutdown(context.Background())

	assert.Empty(t, engine.ListSessions())
}
