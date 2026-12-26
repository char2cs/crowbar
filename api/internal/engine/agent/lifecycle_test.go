package agent_test

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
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

type gatedLog struct {
	slog.Handler
	entered  chan struct{}
	release  chan struct{}
	finished *atomic.Bool
	once     *sync.Once
}

func (gatedLog) Enabled(
	context.Context,
	slog.Level,
) bool {
	return true
}

func (g gatedLog) Handle(
	_ context.Context,
	record slog.Record,
) error {
	if !strings.HasPrefix(record.Message, "agent: descriptor") {
		return nil
	}
	g.once.Do(func() { close(g.entered) })
	<-g.release
	g.finished.Store(true)
	return nil
}

func TestAgentStartup_LogsDescriptorFindingsBehindTheStartAndShutdownWaits(t *testing.T) {
	w := newWorld(t)
	require.NoError(t, os.MkdirAll(filepath.Join(w.home, "descriptors"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(w.home, "descriptors", "claude.yaml"), []byte("broken: ["), 0o600))
	gate := gatedLog{
		Handler: slog.DiscardHandler, entered: make(chan struct{}), release: make(chan struct{}),
		finished: &atomic.Bool{}, once: &sync.Once{},
	}
	previous := slog.Default()
	slog.SetDefault(slog.New(gate))
	t.Cleanup(func() { slog.SetDefault(previous) })

	w.agent.Lifecycle.WarmCatalog(t.Context())
	<-gate.entered
	done := make(chan error, 1)
	go func() { done <- w.agent.Lifecycle.Shutdown(context.WithoutCancel(t.Context())) }()
	close(gate.release)

	require.NoError(t, <-done)
	assert.True(t, gate.finished.Load())
}

func TestShutdown_ASecondCallAnswersWhatTheFirstDid(t *testing.T) {
	w := newWorld(t)

	require.NoError(t, w.agent.Lifecycle.Shutdown(t.Context()))
	require.NoError(t, w.agent.Lifecycle.Shutdown(t.Context()))
}
