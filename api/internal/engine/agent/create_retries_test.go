package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

var _ structure.RetryCreates = (*agent.CreateRetries)(nil)

func TestCreateRetriesRetry_BringsAFailedThreadBackToPending(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	_, err := w.agent.Threads().Fail(t.Context(), "t1", "boom")
	require.NoError(t, err)

	require.NoError(t, w.agent.CreateRetries().Retry(t.Context(), domain.ThreadID("t1")))

	got, getErr := w.agent.Threads().Get(t.Context(), "t1")
	require.NoError(t, getErr)
	assert.Equal(t, "pending", got.State)
}

func TestCreateRetriesRetry_RefusesAThreadThatNeverFailed(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")

	err := w.agent.CreateRetries().Retry(t.Context(), domain.ThreadID("t1"))

	require.Error(t, err)
}
