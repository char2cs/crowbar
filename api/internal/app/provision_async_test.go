package app

import (
	"context"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
)

type provisionRuns struct {
	ran []newthread.CreateRequest
}

func (p *provisionRuns) Run(
	_ context.Context,
	req newthread.CreateRequest,
) error {
	p.ran = append(p.ran, req)
	return nil
}

func TestProvisionAsync_SubmitReturnsBeforeTheFlowRuns(t *testing.T) {
	runs := &provisionRuns{}
	running := &sync.WaitGroup{}
	req := newthread.CreateRequest{ID: "thread-1", Space: "space-1", Folder: "folder-1"}

	err := (&provisionAsync{flow: runs, running: running}).Submit(t.Context(), req)
	running.Wait()

	require.NoError(t, err)
	assert.Equal(t, []newthread.CreateRequest{req}, runs.ran)
}
