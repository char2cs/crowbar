package spec

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/hook"
)

const (
	HookSessionStart    = hook.SessionStart
	HookUserPrompt      = hook.UserPrompt
	HookTurnStop        = hook.TurnStop
	HookToolPre         = hook.ToolPre
	HookToolPost        = hook.ToolPost
	HookSubagentPre     = hook.SubagentPre
	HookSubagentPost    = hook.SubagentPost
	HookNotification    = hook.Notification
	HookWarning         = hook.Warning
	HookPermission      = hook.Permission
	HookCompactPre      = hook.CompactPre
	HookCompactPost     = hook.CompactPost
	HookSessionEnd      = hook.SessionEnd
	HookTelemetry       = hook.Telemetry
	HookToolFail        = hook.ToolFail
	HookElicitation     = hook.Elicitation
	HookMessageDelta    = hook.MessageDelta
	HookReasoningDelta  = hook.ReasoningDelta
	HookToolOutputDelta = hook.ToolOutputDelta
	HookTurnFailed      = hook.TurnFailed
	HookTerminalInput   = hook.TerminalInput
	HookIdle            = hook.Idle
	HookPlanUpdate      = hook.PlanUpdate
	HookPlanStep        = hook.PlanStep
	HookSubagentResult  = hook.SubagentResult
	HookDiffUpdate      = hook.DiffUpdate
	HookMessageComplete = hook.MessageComplete
	FailureAuth         = "auth"
	FailureLimit        = hook.FailureLimit
	FailureOverloaded   = "overloaded"
	ShellKindShell      = "shell"
	ShellKindMonitor    = "monitor"
)
