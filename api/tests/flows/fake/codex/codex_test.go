package codex_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/port"
)

func TestNew(t *testing.T) {
	plan, err := fake.Parse([]byte("steps: [{do: text, text: hi}, {do: hang}]\n"))
	require.NoError(t, err)
	server, err := codex.New(plan, port.SystemPacer, port.Sequence("id"), port.NewFileSessions(t.TempDir()), noTools())
	require.NoError(t, err)
	require.NotNil(t, server)
}

func TestServeHandshake(t *testing.T) {
	r := testkit.Start(t, "steps: [{do: text, text: hi}]\n")
	r.Begin()
	require.NotEmpty(t, r.Thread)
	unknown := r.Call("config/mcpServer/reload", map[string]any{})
	require.Empty(t, unknown.Result)
	require.Nil(t, unknown.Error)
	require.NoError(t, r.Finish())
}
