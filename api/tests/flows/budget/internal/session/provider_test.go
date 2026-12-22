package session

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	flowskit "github.com/char2cs/crowbar/api/tests/flows/internal/testkit"
)

func record(
	t *testing.T,
	provider Provider,
	kind string,
	body string,
) {
	t.Helper()
	dir := filepath.Join(provider.claude, kind)
	require.NoError(t, os.MkdirAll(dir, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "session"), []byte(body), 0o600))
}

func TestProviderReadsWhenItWasReached(t *testing.T) {
	tests := []struct {
		name     string
		launches string
		inputs   string
		launched int64
		received int64
	}{
		{name: "nothing yet"},
		{name: "launched with the prompt", launches: "argv: -- token\ncwd: /w\npid: 1\nat: 7\n", launched: 7, received: 7},
		{name: "typed to a running provider", launches: "argv: --x\nat: 3\n", inputs: "line: token\nat: 9\n", received: 9},
		{name: "a record still being written", launches: "argv: -- token\ncwd: /w\npid: 1\nat: 1"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			provider := Provider{claude: t.TempDir()}
			record(t, provider, launchesDir, tc.launches)
			record(t, provider, inputsDir, tc.inputs)
			requireStamp(t, provider.Launched, tc.launched)
			requireStamp(t, provider.Received, tc.received)
		})
	}
}

func requireStamp(
	t *testing.T,
	look func(string) (time.Time, bool, error),
	want int64,
) {
	t.Helper()
	at, found, err := look("token")
	require.NoError(t, err)
	require.Equal(t, want != 0, found)
	if found {
		require.Equal(t, want, at.UnixNano())
	}
}

func TestProviderRejectsAnUnreadableTime(t *testing.T) {
	provider := Provider{claude: t.TempDir()}
	record(t, provider, launchesDir, "argv: -- token\nat: soon\n")
	_, _, err := provider.Launched("token")
	require.ErrorIs(t, err, ErrNoStamp)
}

func TestNewSpecPointsTheEngineAtTheFakeProvider(t *testing.T) {
	dir := t.TempDir()
	spec, provider, err := NewSpec(context.Background(), daemon.Binary{Path: flowskit.PathsBinary(t)}, "/fakes", dir)
	require.NoError(t, err)
	require.Equal(t, "/fakes", spec.Fakes)
	require.Equal(t, daemon.V1, spec.Version)
	require.Equal(t, provider.claude, spec.Env["CLAUDE_CONFIG_DIR"])
	require.FileExists(t, spec.Env["CROWBAR_FAKE_SCRIPT"])
	require.DirExists(t, provider.claude)
}
