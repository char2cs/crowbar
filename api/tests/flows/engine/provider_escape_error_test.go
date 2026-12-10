package engine_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

func TestProviderEscapeError(t *testing.T) {
	err := error(&engine.ProviderEscapeError{Members: []engine.Member{
		{PID: 7, Command: "/home/u/.local/bin/claude"},
	}})
	require.ErrorIs(t, err, engine.ErrProviderEscaped)
	require.EqualError(t, err, "engine: a provider process is not a fake: 7 /home/u/.local/bin/claude")
}
