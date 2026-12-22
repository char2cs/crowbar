package launch_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/launch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/handoff"
)

type noAncestors struct {
	handoff.Handoff
}

func (noAncestors) ThreadContext(
	context.Context,
	string,
) (
	string,
	error,
) {
	return "", nil
}

func TestThreadContexts_AThreadWithoutAncestorsHasNoContext(t *testing.T) {
	got, err := launch.NewThreadContexts(noAncestors{}).Context(t.Context(), "t1")

	require.NoError(t, err)
	assert.Empty(t, got)
}
