package hookdoc_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/subagent"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func TestParse_BuildsSubagentAndInterruptEvents(t *testing.T) {
	d := probeDescriptor(map[string]map[string]string{
		descriptor.HookSubagentPre:  {"scope_id": "agent_id", "agent_type": "agent_type"},
		descriptor.HookSubagentPost: {"scope_id": "agent_id", "result": "last", "status": "state", "usage.tokens": "used.tokens"},
		descriptor.HookNotification: {"message": "message"},
		descriptor.HookPermission:   {"message": "tool_name"},
		descriptor.HookCompactPre:   {"trigger": "trigger"},
		descriptor.HookCompactPost:  {"trigger": "trigger"},
	})

	sub, err := parse(d, descriptor.HookSubagentPre, []byte(`{"agent_id":"a1","agent_type":"explore"}`))
	require.NoError(t, err)
	require.NotNil(t, sub.Subagent)
	assert.Equal(t, "a1", sub.Subagent.ID)
	assert.Equal(t, "explore", sub.Subagent.AgentType)
	assert.Nil(t, sub.Subagent.Usage, "nothing spent is reported")

	stop, err := parse(d, descriptor.HookSubagentPost, []byte(`{"agent_id":"a1","last":"done it","state":"x","used":{"tokens":12}}`))
	require.NoError(t, err)
	assert.Equal(t, subagent.Event{ID: "a1", Result: "done it", Status: "x", Usage: &subagent.Usage{Tokens: 12}},
		*stop.Subagent)

	note, err := parse(d, descriptor.HookNotification, []byte(`{"message":"waiting on you"}`))
	require.NoError(t, err)
	require.NotNil(t, note.Interrupt)
	assert.Equal(t, canonical.InterruptNotification, note.Interrupt.Kind)
	assert.Equal(t, "waiting on you", note.Interrupt.Detail)
	assert.False(t, note.Interrupt.Resolved)

	perm, err := parse(d, descriptor.HookPermission, []byte(`{"tool_name":"Bash"}`))
	require.NoError(t, err)
	require.NotNil(t, perm.Interrupt)
	assert.Equal(t, canonical.InterruptPermission, perm.Interrupt.Kind)

	pre, err := parse(d, descriptor.HookCompactPre, []byte(`{"trigger":"auto"}`))
	require.NoError(t, err)
	require.NotNil(t, pre.Interrupt)
	assert.Equal(t, canonical.InterruptCompaction, pre.Interrupt.Kind)
	assert.False(t, pre.Interrupt.Resolved)

	post, err := parse(d, descriptor.HookCompactPost, []byte(`{"trigger":"auto"}`))
	require.NoError(t, err)
	require.NotNil(t, post.Interrupt)
	assert.True(t, post.Interrupt.Resolved, "a completed compaction is a resolved interruption")
}
