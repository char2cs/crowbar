package runtimespec_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/runtimespec"
)

func TestHookEvents_CarryTheWireStringsTheHooksSend(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want string
	}{
		{"session_start", runtimespec.HookSessionStart, "session_start"},
		{"user_prompt", runtimespec.HookUserPrompt, "user_prompt"},
		{"turn_stop", runtimespec.HookTurnStop, "turn_stop"},
		{"tool_pre", runtimespec.HookToolPre, "tool_pre"},
		{"tool_post", runtimespec.HookToolPost, "tool_post"},
		{"subagent_pre", runtimespec.HookSubagentPre, "subagent_pre"},
		{"subagent_post", runtimespec.HookSubagentPost, "subagent_post"},
		{"notification", runtimespec.HookNotification, "notification"},
		{"warning", runtimespec.HookWarning, "warning"},
		{"permission", runtimespec.HookPermission, "permission"},
		{"compact_pre", runtimespec.HookCompactPre, "compact_pre"},
		{"compact_post", runtimespec.HookCompactPost, "compact_post"},
		{"session_end", runtimespec.HookSessionEnd, "session_end"},
		{"telemetry", runtimespec.HookTelemetry, "telemetry"},
		{"tool_fail", runtimespec.HookToolFail, "tool_fail"},
		{"elicitation", runtimespec.HookElicitation, "elicitation"},
		{"message_delta", runtimespec.HookMessageDelta, "message_delta"},
		{"reasoning_delta", runtimespec.HookReasoningDelta, "reasoning_delta"},
		{"tool_output_delta", runtimespec.HookToolOutputDelta, "tool_output_delta"},
		{"turn_failed", runtimespec.HookTurnFailed, "turn_failed"},
		{"terminal_input", runtimespec.HookTerminalInput, "terminal_input"},
		{"idle", runtimespec.HookIdle, "idle"},
		{"plan_update", runtimespec.HookPlanUpdate, "plan_update"},
		{"plan_step", runtimespec.HookPlanStep, "plan_step"},
		{"subagent_result", runtimespec.HookSubagentResult, "subagent_result"},
		{"diff_update", runtimespec.HookDiffUpdate, "diff_update"},
		{"message_complete", runtimespec.HookMessageComplete, "message_complete"},
		{"failure auth", runtimespec.FailureAuth, "auth"},
		{"failure limit", runtimespec.FailureLimit, "limit"},
		{"failure overloaded", runtimespec.FailureOverloaded, "overloaded"},
		{"shell kind shell", runtimespec.ShellKindShell, "shell"},
		{"shell kind monitor", runtimespec.ShellKindMonitor, "monitor"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.got)
		})
	}
}
