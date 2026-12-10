package agent_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

func TestProvidersSlashCatalog_RefusesWhenItCannotProbe(t *testing.T) {
	w := newWorld(t)
	w.create(t, "t1")
	tests := []struct {
		name     string
		threadID string
	}{
		{"a thread whose folder is missing", "t1"},
		{"an unknown thread", "nope"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := w.agent.Providers().SlashCatalog(t.Context(), tc.threadID)

			require.Error(t, err)
			assert.NotErrorIs(t, err, agent.ErrSlashSuperseded)
		})
	}
}

func liveContext(
	t *testing.T,
) context.Context {
	t.Helper()
	return t.Context()
}

func cancelledContext(
	t *testing.T,
) context.Context {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	return ctx
}

func TestSlashError_MapsEachProbeFailureToItsProblem(t *testing.T) {
	tests := []struct {
		name string
		ctx  func(*testing.T) context.Context
		err  error
		want error
	}{
		{"an unsupported provider", liveContext, discovery.ErrCatalogUnsupported, agent.ErrSlashUnsupported},
		{"a timeout", liveContext, discovery.ErrProbeTimeout, agent.ErrSlashTimeout},
		{"a missing command", liveContext, discovery.ErrProbeCommandUnavailable, agent.ErrSlashUnavailable},
		{"too much output", liveContext, discovery.ErrProbeOutputLimit, agent.ErrSlashOutputLimit},
		{"a failing command", liveContext, spawn.ErrCommandFailed, agent.ErrSlashCommandFailed},
		{"malformed output", liveContext, discovery.ErrCatalogMalformedOutput, agent.ErrSlashMalformed},
		{"a newer request cancelling this one", liveContext, context.Canceled, agent.ErrSlashSuperseded},
		{"the caller giving up", cancelledContext, context.Canceled, context.Canceled},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.ErrorIs(t, agent.SlashError(tc.ctx(t), tc.err), tc.want)
		})
	}
	assert.NotErrorIs(t, agent.SlashError(t.Context(), errors.New("boom")), agent.ErrSlashTimeout)
}
