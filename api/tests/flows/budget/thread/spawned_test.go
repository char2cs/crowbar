package thread

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/session"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	flowskit "github.com/char2cs/crowbar/api/tests/flows/internal/testkit"
)

const providerStartup = 5 * time.Millisecond

func providerIn(
	t *testing.T,
) (
	provider session.Provider,
	claude string,
) {
	t.Helper()
	spec, provider, err := session.NewSpec(context.Background(), daemon.Binary{Path: flowskit.PathsBinary(t)}, "/fakes", t.TempDir())
	require.NoError(t, err)
	return provider, spec.Env["CLAUDE_CONFIG_DIR"]
}

func launch(
	t *testing.T,
	claude string,
	prompt string,
) {
	t.Helper()
	dir := filepath.Join(claude, "fake-claude-launches")
	require.NoError(t, os.MkdirAll(dir, 0o700))
	at := time.Now()
	entry := fmt.Sprintf("argv: -- %s\ncwd: /w\npid: 1\nat: %d\nready: %d\n", prompt, at.UnixNano(), at.Add(providerStartup).UnixNano())
	require.NoError(t, os.WriteFile(filepath.Join(dir, "s"), []byte(entry), 0o600))
}

func TestSpawnTimesTheProviderStart(t *testing.T) {
	provider, claude := providerIn(t)
	open := &fakeSession{answer: func(
		request binding.Request,
	) string {
		var body struct {
			Prompt string `json:"prompt"`
		}
		require.NoError(t, json.Unmarshal(request.Body, &body))
		launch(t, claude, body.Prompt)
		return `{}`
	}}
	samples, err := sceneOn(open, provider).spawns(context.Background())
	require.NoError(t, err)
	require.Len(t, samples, actions)
	require.Positive(t, samples[0])
}

func TestSpawnNeedsTheProviderToStart(t *testing.T) {
	provider, _ := providerIn(t)
	ctx, cancel := context.WithCancel(context.Background())
	open := &fakeSession{answer: func(binding.Request) string {
		cancel()
		return `{}`
	}}
	_, err := sceneOn(open, provider).spawn(ctx, "t", "p")
	require.ErrorIs(t, err, context.Canceled)
}
