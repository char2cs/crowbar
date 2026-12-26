package parse_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/parse"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

const minimalDescriptor = `
id: acme
display_name: Acme
protocol_version: { min: "1.0", max: "1.9" }
runtime:
  transport: api
  api:
    protocol: jsonrpc2
    serve: [acme, serve]
  spawn:
    cmd: acme
events:
  session_start:
    in: thread/started
    map: { session_id: thread.id }
  turn_stop:
    in: turn/completed
    map: { message: turn.lastAgentMessage }
  tool_pre:
    in: item/started
    when: { item.type: { any_of: [commandExecution, fileChange] } }
    map: { tool_id: item.id }
  permission:
    ask: approval/request
    timeout_seconds: 270
    map: { prompt_id: "$rpc.id" }
    reply: { allow: '{"decision":"approved"}', deny: '{"decision":"denied"}' }
  compact_start:
    out: thread/compact/start
    send: { threadId: "{session_id}" }
`

func mustParse(
	t *testing.T,
	document string,
) *spec.Descriptor {
	t.Helper()
	d, err := parse.Parse([]byte(document))
	require.NoError(t, err)
	return d
}

func replaceOnce(
	document string,
	old string,
	replacement string,
) string {
	return strings.Replace(document, old, replacement, 1)
}

func TestParse_LoadsEachDirection(t *testing.T) {
	d := mustParse(t, minimalDescriptor)

	assert.Equal(t, "thread/started", d.Events["session_start"].In.Name())
	assert.Equal(t, "thread/compact/start", d.Events["compact_start"].Out.Name())
	assert.Equal(t, "approval/request", d.Events["permission"].Ask.Name())
	assert.Equal(t, 270, d.Events["permission"].TimeoutSeconds)
	assert.NotEmpty(t, d.Events["permission"].Reply["allow"])
	assert.Equal(t, []string{"commandExecution", "fileChange"}, d.Events["tool_pre"].When["item.type"])
	assert.Equal(t, "{session_id}", d.Events["compact_start"].Send["threadId"])
}

func TestParse_PerEventTransportOverridesTheRuntimeDefault(t *testing.T) {
	mixed := replaceOnce(minimalDescriptor,
		"  compact_start:\n    out: thread/compact/start",
		"  compact_start:\n    transport: hooks\n    out: thread/compact/start")
	d := mustParse(t, mixed)

	for event, want := range map[string]string{
		"compact_start": "hooks",
		"session_start": "api",
		"not_declared":  "api",
	} {
		assert.Equal(t, want, d.TransportFor(event), event)
	}
}

func TestParse_RejectsWhatTheVocabularyForbids(t *testing.T) {
	tests := []struct {
		name    string
		old     string
		changed string
		want    string
	}{
		{
			name:    "an event outside the vocabulary",
			old:     "  session_start:",
			changed: "  not_an_event:",
			want:    "not_an_event",
		},
		{
			name:    "a missing required field",
			old:     "map: { message: turn.lastAgentMessage }",
			changed: "map: {}",
			want:    "message",
		},
		{
			name:    "a reply the event does not declare",
			old:     `deny: '{"decision":"denied"}'`,
			changed: `shrug: '{}'`,
			want:    "shrug",
		},
		{
			name:    "a direction mismatch",
			old:     "    out: thread/compact/start",
			changed: "    in: thread/compact/start",
			want:    "vocabulary says it is out",
		},
		{
			name:    "an event naming nothing",
			old:     "    in: thread/started\n",
			changed: "",
			want:    "it names nothing",
		},
		{
			name:    "an unknown field in a map",
			old:     "map: { session_id: thread.id }",
			changed: "map: { session_id: thread.id, no_such_field: x }",
			want:    "no_such_field",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parse.Parse([]byte(replaceOnce(minimalDescriptor, tc.old, tc.changed)))

			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.want)
		})
	}
}
