package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseAnswer(t *testing.T) {
	tests := []struct {
		name           string
		raw            string
		wantBlocksStop bool
		wantDeniesTool bool
		wantDeniesPerm bool
		wantReason     string
	}{
		{name: "empty", raw: ""},
		{name: "not json", raw: "ok"},
		{name: "stop block", raw: `{"decision":"block","reason":"next"}`, wantBlocksStop: true, wantReason: "next"},
		{
			name:           "tool deny",
			raw:            `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny"}}`,
			wantDeniesTool: true,
		},
		{
			name:           "permission deny",
			raw:            `{"hookSpecificOutput":{"hookEventName":"PermissionRequest","decision":{"behavior":"deny","message":"no"}}}`,
			wantDeniesPerm: true,
		},
		{name: "permission allow", raw: `{"hookSpecificOutput":{"decision":{"behavior":"allow"}}}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			answer := ParseAnswer(tc.raw)
			require.Equal(t, tc.wantBlocksStop, answer.BlocksStop())
			require.Equal(t, tc.wantDeniesTool, answer.DeniesTool())
			require.Equal(t, tc.wantDeniesPerm, answer.DeniesPermission())
			require.Equal(t, tc.wantReason, answer.Reason)
		})
	}
}
