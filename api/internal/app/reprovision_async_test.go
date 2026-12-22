package app

import (
	"context"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type reprovisionRuns struct {
	retried []thread.ID
}

func (p *reprovisionRuns) Retry(
	_ context.Context,
	id thread.ID,
) error {
	p.retried = append(p.retried, id)
	return nil
}

func TestReprovisionAsync_RetryReturnsBeforeTheFlowRuns(t *testing.T) {
	runs := &reprovisionRuns{}
	running := &sync.WaitGroup{}

	err := (&reprovisionAsync{flow: runs, running: running}).Retry(t.Context(), thread.ID("thread-1"))
	running.Wait()

	require.NoError(t, err)
	assert.Equal(t, []thread.ID{"thread-1"}, runs.retried)
}
