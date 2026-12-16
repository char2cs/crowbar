package internal

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOpenAgent_BuildsTheAgentEngine(t *testing.T) {
	built := fullLayers(t)

	assert.NotNil(t, built.agent)
}

func TestOpenAgent_LogsTheFindingsOfABlockedDescriptorOverride(t *testing.T) {
	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	e := testEnv(t)
	dir := filepath.Join(e.home.Root(), "descriptors")
	require.NoError(t, os.MkdirAll(dir, 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "hermes.yaml"), []byte("id: hermes\nruntime: [unterminated\n"), 0o600))

	s, err := openStack(t.Context(), e, stepsThrough(t, "agent"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = s.close(context.Background()) })

	assert.Contains(t, logs.String(), "descriptor override refused")
	assert.Contains(t, logs.String(), "provider=hermes")
}
