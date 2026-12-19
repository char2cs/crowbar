package descriptor

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

const (
	HookSessionStart    = spec.HookSessionStart
	HookUserPrompt      = spec.HookUserPrompt
	HookTurnStop        = spec.HookTurnStop
	HookToolPre         = spec.HookToolPre
	HookToolPost        = spec.HookToolPost
	HookSubagentPre     = spec.HookSubagentPre
	HookSubagentPost    = spec.HookSubagentPost
	HookNotification    = spec.HookNotification
	HookWarning         = spec.HookWarning
	HookPermission      = spec.HookPermission
	HookCompactPre      = spec.HookCompactPre
	HookCompactPost     = spec.HookCompactPost
	HookSessionEnd      = spec.HookSessionEnd
	HookTelemetry       = spec.HookTelemetry
	HookToolFail        = spec.HookToolFail
	HookElicitation     = spec.HookElicitation
	HookMessageDelta    = spec.HookMessageDelta
	HookReasoningDelta  = spec.HookReasoningDelta
	HookToolOutputDelta = spec.HookToolOutputDelta
	HookTurnFailed      = spec.HookTurnFailed
	HookTerminalInput   = spec.HookTerminalInput
	HookIdle            = spec.HookIdle
	HookPlanUpdate      = spec.HookPlanUpdate
	HookPlanStep        = spec.HookPlanStep
	HookSubagentResult  = spec.HookSubagentResult
	HookDiffUpdate      = spec.HookDiffUpdate
	HookMessageComplete = spec.HookMessageComplete
	FailureAuth         = spec.FailureAuth
	FailureLimit        = spec.FailureLimit
	FailureOverloaded   = spec.FailureOverloaded
	ShellKindShell      = spec.ShellKindShell
	ShellKindMonitor    = spec.ShellKindMonitor
)
