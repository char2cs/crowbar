package agent_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestIngestStages_AHookOfAnUnknownRunnerIsDeadLettered(t *testing.T) {
	w := newWorld(t)

	_, err := agent.StagesOf(w.agent).Hook.Hook(t.Context(), "no-runner", claude, "Stop", []byte(`{}`), model.ChannelAPI)

	require.Error(t, err)
}
