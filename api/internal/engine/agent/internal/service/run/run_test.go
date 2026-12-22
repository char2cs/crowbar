package run_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/run"
)

type halted struct {
	threads []string
}

func (h *halted) Stop(
	_ context.Context,
	threadID string,
) error {
	h.threads = append(h.threads, threadID)
	return nil
}

func TestNew_StopReachesTheThreadStopper(t *testing.T) {
	stopper := &halted{}

	require.NoError(t, run.New(run.Deps{Stop: stopper}).Stop(t.Context(), "t1"))

	assert.Equal(t, []string{"t1"}, stopper.threads)
}
