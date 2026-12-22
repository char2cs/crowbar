package dispatch_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/dispatch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/process"
)

type outgoing struct {
	process.Displacing
	marked []string
}

func (o *outgoing) MarkOutgoingEnding(
	threadID string,
) {
	o.marked = append(o.marked, threadID)
}

func (o *outgoing) QuitOutgoingCLI(
	context.Context,
	string,
) error {
	return nil
}

func TestPromptDisplacer_ADormantThreadHasNothingToDisplace(t *testing.T) {
	ender := &outgoing{}
	displacer := dispatch.NewPromptDisplacer(ender)

	displacer.MarkDisplaced("t1")

	require.NoError(t, displacer.QuitOutgoing(t.Context(), "t1"))
	assert.Equal(t, []string{"t1"}, ender.marked)
}
