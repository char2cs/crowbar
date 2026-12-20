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

	"github.com/char2cs/crowbar/api/internal/internal/stack"
)

func checkOpenAgent_BuildsTheAgentEngine(
	t *testing.T,
	built builtStack,
) {
	assert.NotNil(t, built.Agent)
}

func TestOpenAgent_LogsTheFindingsOfABlockedDescriptorOverride(t *testing.T) {
	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	e := testEnv(t)
	dir := filepath.Join(e.Home.Root(), "descriptors")
	require.NoError(t, os.MkdirAll(dir, 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "hermes.yaml"), []byte("id: hermes\nruntime: [unterminated\n"), 0o600))

	s, err := stack.Open(t.Context(), e, stepsThrough(t, &Container{}, "agent"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = s.Close(context.Background()) })

	assert.Contains(t, logs.String(), "descriptor override refused")
	assert.Contains(t, logs.String(), "provider=hermes")
}
