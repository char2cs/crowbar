package run_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/run"
)

type compacting struct {
	steps []string
}

func (c *compacting) ArmManualCompaction(
	chatID string,
) {
	c.steps = append(c.steps, "arm "+chatID)
}

func (c *compacting) Compact(
	_ context.Context,
	threadID string,
) error {
	c.steps = append(c.steps, "compact "+threadID)
	return nil
}

func TestRunningCompact_ArmsTheManualCompactionBeforeAskingForIt(t *testing.T) {
	recorded := &compacting{}

	require.NoError(t, run.New(run.Deps{Compact: recorded, Ingest: recorded}).Compact(t.Context(), "t1"))

	assert.Equal(t, []string{"arm t1", "compact t1"}, recorded.steps)
}
