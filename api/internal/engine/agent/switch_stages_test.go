package agent_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestSwitchStages_SwitchingAThreadThatDoesNotExistFails(t *testing.T) {
	w := newWorld(t)

	_, err := agent.StagesOf(w.agent).Switching.Switch(t.Context(), "gone", claude, "chat")

	require.Error(t, err)
}
