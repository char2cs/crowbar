package limit_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/tool"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lookup/limit"
)

const added = `id: added-agent
spawn: {cmd: "true", interactive_required: true}
hooks_injection: [{set_env: {name: H, value: "{hook_curl} {hook_url}"}}]
events: {session_start: {in: s, map: {session_id: s}}, user_prompt: {in: u, map: {session_id: s, message: p}}, turn_stop: {in: t, map: {session_id: s, message: m}}}
runtime: {transport: hooks, hooks: {format: json}}
surfaces: {chat: {channel: hooks, start_here: true}, terminal: {channel: hooks, start_here: true}}
mcp_wire: {kind: relay, max_servers: 4, tool_wait_sec: 10}
`

func TestToolLimits_AreWhatEachDescriptorDeclares(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, "descriptors")
	require.NoError(t, os.MkdirAll(dir, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "added-agent.yaml"), []byte(added), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "hermes.yaml"), []byte("id: hermes\n"), 0o600))

	limits, err := limit.New(descriptor.New(home)).List(t.Context())

	require.NoError(t, err)
	assert.Equal(t, []tool.Limits{
		{ProviderID: "added-agent", DisplayName: "Added Agent", Servers: 4, Wait: 10 * time.Second},
		{ProviderID: "claude", DisplayName: "Claude"},
		{ProviderID: "codex", DisplayName: "Codex"},
		{ProviderID: "hermes", DisplayName: "Hermes", Servers: 16, Wait: 25 * time.Second},
	}, limits)
}

func TestToolLimits_TellsWhenTheyCannotBeRead(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := limit.New(descriptor.New("")).List(ctx)

	require.ErrorIs(t, err, context.Canceled)
}
