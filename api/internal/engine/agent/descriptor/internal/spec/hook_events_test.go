package spec_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func TestHookEvents_CarryTheWireStringsTheHooksSend(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want string
	}{
		{"session_start", spec.HookSessionStart, "session_start"},
		{"user_prompt", spec.HookUserPrompt, "user_prompt"},
		{"turn_stop", spec.HookTurnStop, "turn_stop"},
		{"tool_pre", spec.HookToolPre, "tool_pre"},
		{"tool_post", spec.HookToolPost, "tool_post"},
		{"subagent_pre", spec.HookSubagentPre, "subagent_pre"},
		{"subagent_post", spec.HookSubagentPost, "subagent_post"},
		{"notification", spec.HookNotification, "notification"},
		{"warning", spec.HookWarning, "warning"},
		{"permission", spec.HookPermission, "permission"},
		{"compact_pre", spec.HookCompactPre, "compact_pre"},
		{"compact_post", spec.HookCompactPost, "compact_post"},
		{"session_end", spec.HookSessionEnd, "session_end"},
		{"telemetry", spec.HookTelemetry, "telemetry"},
		{"tool_fail", spec.HookToolFail, "tool_fail"},
		{"elicitation", spec.HookElicitation, "elicitation"},
		{"message_delta", spec.HookMessageDelta, "message_delta"},
		{"reasoning_delta", spec.HookReasoningDelta, "reasoning_delta"},
		{"tool_output_delta", spec.HookToolOutputDelta, "tool_output_delta"},
		{"turn_failed", spec.HookTurnFailed, "turn_failed"},
		{"terminal_input", spec.HookTerminalInput, "terminal_input"},
		{"idle", spec.HookIdle, "idle"},
		{"plan_update", spec.HookPlanUpdate, "plan_update"},
		{"plan_step", spec.HookPlanStep, "plan_step"},
		{"subagent_result", spec.HookSubagentResult, "subagent_result"},
		{"diff_update", spec.HookDiffUpdate, "diff_update"},
		{"message_complete", spec.HookMessageComplete, "message_complete"},
		{"failure auth", spec.FailureAuth, "auth"},
		{"failure limit", spec.FailureLimit, "limit"},
		{"failure overloaded", spec.FailureOverloaded, "overloaded"},
		{"shell kind shell", spec.ShellKindShell, "shell"},
		{"shell kind monitor", spec.ShellKindMonitor, "monitor"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.got)
		})
	}
}
