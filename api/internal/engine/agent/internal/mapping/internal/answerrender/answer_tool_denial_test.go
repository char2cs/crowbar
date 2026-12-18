package answerrender_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/answerrender"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func TestAnswerRenderer_ToolDenialRefusesTheCallWithItsReasonAsJSON(t *testing.T) {
	for _, id := range []string{"claude", "codex"} {
		t.Run(id, func(t *testing.T) {
			d, err := descriptor.New("").Get(context.Background(), id, nil)
			require.NoError(t, err)

			stdout, ok := answerrender.NewAnswerRenderer(d).ToolDenial(`write "elsewhere"`)

			require.True(t, ok)
			var reply map[string]map[string]string
			require.NoError(t, json.Unmarshal([]byte(stdout), &reply))
			assert.Equal(t, map[string]string{
				"hookEventName":            "PreToolUse",
				"permissionDecision":       "deny",
				"permissionDecisionReason": `write "elsewhere"`,
			}, reply["hookSpecificOutput"])
		})
	}
}

func TestAnswerRenderer_ToolDenialIsAbsentWithoutADenyReply(t *testing.T) {
	tests := []struct {
		name string
		d    *descriptor.Descriptor
	}{
		{name: "event not declared", d: &descriptor.Descriptor{}},
		{
			name: "no deny template",
			d: &descriptor.Descriptor{Events: map[string]descriptor.EventSpec{
				descriptor.HookToolPre: {Reply: map[string]string{"allow": "{}"}},
			}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, ok := answerrender.NewAnswerRenderer(test.d).ToolDenial("why")

			assert.False(t, ok)
		})
	}
}
