package agent_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

func TestIngestStages_AHookOfAnUnknownRunnerIsDeadLettered(t *testing.T) {
	w := newWorld(t)

	_, err := agent.StagesOf(w.agent).Hook.Hook(t.Context(), "no-runner", claude, "Stop", []byte(`{}`), session.ChannelAPI)

	require.Error(t, err)
}
