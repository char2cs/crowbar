package hermesfake_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	hermesfake "github.com/char2cs/crowbar/api/tests/flows/fake/hermes"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

const shellRelay = `while IFS= read -r line; do
  id=$(printf '%s' "$line" | sed -n 's/.*"id":\([0-9]*\).*/\1/p')
  case "$line" in
    *'"initialize"'*) printf '{"jsonrpc":"2.0","id":%s,"result":{}}\n' "$id" ;;
    *'"tools/list"'*) printf '{"jsonrpc":"2.0","id":%s,"result":{"tools":[{"name":"%s"}]}}\n' "$id" "$RELAY_TOOL" ;;
  esac
done`

func TestExecSpawnSpeaksMCPWithAChildProcess(t *testing.T) {
	parsed, err := script.Parse([]byte("steps:\n  - do: text\n    text: hi\n"))
	require.NoError(t, err)
	gateway, err := hermesfake.NewGateway(t.Context(), parsed, hermesfake.Deps{Spawn: hermesfake.ExecSpawn})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, gateway.Close()) })
	r := &rig{t: t, gateway: gateway}
	client := r.dial()
	response := client.call("session.create", map[string]any{"editor": map[string]any{"mcp_servers": []map[string]any{{
		"name":    "crw",
		"command": "sh",
		"args":    []string{"-c", shellRelay},
		"env":     []map[string]string{{"name": "RELAY_TOOL", "value": "from-env"}},
	}}}})
	session := text(object(response["result"])["session_id"])

	names, err := gateway.ListTools(t.Context(), session, "crw")

	require.NoError(t, err)
	require.Equal(t, []string{"from-env"}, names)
}

func TestExecSpawnReportsACommandThatCannotStart(t *testing.T) {
	parsed, err := script.Parse([]byte("steps:\n  - do: text\n    text: hi\n"))
	require.NoError(t, err)
	gateway, err := hermesfake.NewGateway(t.Context(), parsed, hermesfake.Deps{Spawn: hermesfake.ExecSpawn})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, gateway.Close()) })
	r := &rig{t: t, gateway: gateway}
	client := r.dial()
	response := client.call("session.create", map[string]any{"editor": map[string]any{"mcp_servers": []map[string]any{{
		"name":    "crw",
		"command": "/nonexistent/crowbar",
	}}}})
	session := text(object(response["result"])["session_id"])

	_, err = gateway.ListTools(t.Context(), session, "crw")

	require.ErrorContains(t, err, "spawn relay crw")
}

func TestExecSpawnReportsARelayThatClosesItsOutput(t *testing.T) {
	parsed, err := script.Parse([]byte("steps:\n  - do: text\n    text: hi\n"))
	require.NoError(t, err)
	gateway, err := hermesfake.NewGateway(t.Context(), parsed, hermesfake.Deps{Spawn: hermesfake.ExecSpawn})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, gateway.Close()) })
	r := &rig{t: t, gateway: gateway}
	client := r.dial()
	response := client.call("session.create", map[string]any{"editor": map[string]any{"mcp_servers": []map[string]any{{
		"name":    "crw",
		"command": "sh",
		"args":    []string{"-c", "read line"},
	}}}})
	session := text(object(response["result"])["session_id"])

	_, err = gateway.ListTools(t.Context(), session, "crw")

	require.ErrorIs(t, err, hermesfake.ErrPeerClosed)
}
