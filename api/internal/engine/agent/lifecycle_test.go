package agent_test

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestShutdown_ClosesTheThreadRecords(t *testing.T) {
	w := newWorld(t)

	require.NoError(t, w.agent.Lifecycle.Shutdown(t.Context()))
}

func TestAgentWarmCatalog_ReturnsAtOnceAndShutdownWaitsForIt(t *testing.T) {
	gate := gatedBin{entered: make(chan struct{}), release: make(chan struct{}), finished: &atomic.Bool{}, once: &sync.Once{}}
	w := newWorldWith(t, gate)

	w.agent.Lifecycle.WarmCatalog(t.Context())
	<-gate.entered
	assert.False(t, gate.finished.Load())
	done := make(chan error, 1)
	go func() { done <- w.agent.Lifecycle.Shutdown(context.WithoutCancel(t.Context())) }()
	close(gate.release)

	require.NoError(t, <-done)
	assert.True(t, gate.finished.Load())
}
