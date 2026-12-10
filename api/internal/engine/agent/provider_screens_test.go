package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestProviderScreens_KnownProvidersHaveScreensAndUnknownOnesDoNot(t *testing.T) {
	w := newWorld(t)
	screens := agent.NewProviderScreens(w.agent)

	_, foundKnown := screens.Screens(t.Context(), claude)
	_, foundUnknown := screens.Screens(t.Context(), "no-such-provider")

	assert.True(t, foundKnown)
	assert.False(t, foundUnknown)
}
