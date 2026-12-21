package testkit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Kinds(events []map[string]any) (
	names []string,
) {
	for _, event := range events {
		names = append(names, Text(event["type"]))
	}
	return names
}

func PayloadOf(event map[string]any) map[string]any {
	return Object(event["payload"])
}

func Object(value any) map[string]any {
	typed, _ := value.(map[string]any)
	return typed
}

const sessionLostCode = 4001

func Text(value any) string {
	typed, _ := value.(string)
	return typed
}

func ErrorOf(response map[string]any) map[string]any {
	return Object(response["error"])
}

func RequireFields(
	t *testing.T,
	got map[string]any,
	want map[string]any,
) {
	t.Helper()
	for key, value := range want {
		require.Equal(t, value, got[key], key)
	}
}

func Editor(servers ...string) map[string]any {
	listed := make([]map[string]any, 0, len(servers))
	for _, name := range servers {
		listed = append(listed, map[string]any{
			"name":    name,
			"command": "crowbar",
			"args":    []string{"mcp", "--relay", "relay-1", "--server", name},
			"env":     []map[string]string{{"name": "CROWBAR_HOME", "value": "/home"}},
		})
	}
	return map[string]any{"mcp_servers": listed}
}

func RunScript(
	t *testing.T,
	source string,
	prompt string,
) (
	*Rig,
	[]map[string]any,
) {
	t.Helper()
	r := NewRig(t, source)
	session := r.Client.Create()
	require.Nil(t, ErrorOf(r.Client.Submit(session, prompt)))
	return r, r.Client.Until("message.complete")
}

func RequireSessionLost(
	t *testing.T,
	response map[string]any,
) {
	t.Helper()
	require.EqualValues(t, sessionLostCode, ErrorOf(response)["code"])
	require.Equal(t, "acp_mcp_policy_conflict", ErrorOf(response)["message"])
}
