package launch_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/launch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/deadletter"
)

type refusedHooks struct {
	deadletter.IngestHook
}

func (refusedHooks) Hook(
	context.Context,
	string,
	string,
	string,
	[]byte,
	model.Channel,
) (
	deadletter.IngestReply,
	error,
) {
	return deadletter.IngestReply{}, errors.New("unknown runner")
}

func TestAPITurnHooks_AHookOfAnUnknownRunnerIsRefused(t *testing.T) {
	hook := launch.NewAPITurnHook(refusedHooks{})

	reply, ask, err := hook(t.Context(), "no-runner", "claude", "Stop", []byte(`{}`))

	require.Error(t, err)
	assert.Empty(t, reply)
	assert.Empty(t, ask)
}
