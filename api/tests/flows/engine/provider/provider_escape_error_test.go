package provider_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/engine/provider"
	"github.com/char2cs/crowbar/api/tests/flows/engine/reap"

	"github.com/stretchr/testify/require"
)

func TestProviderEscapeError(t *testing.T) {
	err := error(&provider.ProviderEscapeError{Members: []reap.Member{
		{PID: 7, Command: "/home/u/.local/bin/claude"},
	}})
	require.ErrorIs(t, err, provider.ErrProviderEscaped)
	require.EqualError(t, err, "engine: a provider process is not a fake: 7 /home/u/.local/bin/claude")
}
