package dispatch_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/dispatch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/process"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type endings struct {
	process.Ending
	ended []string
}

func (e *endings) MarkEnding(
	model.Runner,
	string,
) (
	<-chan struct{},
	bool,
) {
	return nil, true
}

func (e *endings) EndMarked(
	_ context.Context,
	runner model.Runner,
) error {
	e.ended = append(e.ended, runner.ID)
	return nil
}

func TestPromptEndings_AMarkedEndingEndsTheRunner(t *testing.T) {
	ender := &endings{}
	runner := model.Runner{ID: "r1"}
	marked := dispatch.NewPromptEndings(ender)

	first := marked.MarkEnding(runner, model.AgentExitDisplaced)
	err := marked.EndMarked(t.Context(), runner)

	require.NoError(t, err)
	assert.True(t, first)
	assert.Equal(t, []string{"r1"}, ender.ended)
}
