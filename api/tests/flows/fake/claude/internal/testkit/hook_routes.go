package testkit

func HookRoutes() map[string]string {
	return map[string]string{
		"SessionStart": "session_start", "SessionEnd": "session_end", "UserPromptSubmit": "user_prompt",
		"Stop": "turn_stop", "StopFailure": "turn_failed", "MessageDisplay": "message_delta",
		"PreToolUse": "tool_pre", "PostToolUse": "tool_post", "PostToolUseFailure": "tool_fail",
		"SubagentStart": "subagent_pre", "SubagentStop": "subagent_post", "TaskCreated": "plan_step",
		"TaskCompleted": "plan_step", "PermissionRequest": "permission", "Elicitation": "elicitation",
		"PreCompact": "compact_pre", "PostCompact": "compact_post", "statusLine": "telemetry",
	}
}
