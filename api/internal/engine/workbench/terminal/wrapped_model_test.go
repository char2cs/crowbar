package terminal_test

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWrappedModel_ExposesScreenStateAndText(t *testing.T) {
	engine := newEngine(t)
	id, err := engine.CreateCommand(
		context.Background(), spaceFixtureID, t.TempDir(),
		[]string{"/bin/sh", "-c", "printf 'row-one\\nrow-two'; cat"}, os.Environ(), nil,
	)
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		state, stateErr := engine.ScreenState(id)
		return stateErr == nil && strings.Contains(state.Text, "row-two")
	}, awaitTimeout, pollInterval)

	state, err := engine.ScreenState(id)
	require.NoError(t, err)
	assert.Contains(t, state.Text, "row-one")
	assert.Equal(t, 1, state.CursorRow)
}
