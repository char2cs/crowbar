package spec

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

const (
	HookSessionStart    = model.HookSessionStart
	HookUserPrompt      = model.HookUserPrompt
	HookTurnStop        = model.HookTurnStop
	HookToolPre         = model.HookToolPre
	HookToolPost        = model.HookToolPost
	HookSubagentPre     = model.HookSubagentPre
	HookSubagentPost    = model.HookSubagentPost
	HookNotification    = model.HookNotification
	HookWarning         = model.HookWarning
	HookPermission      = model.HookPermission
	HookCompactPre      = model.HookCompactPre
	HookCompactPost     = model.HookCompactPost
	HookSessionEnd      = model.HookSessionEnd
	HookTelemetry       = model.HookTelemetry
	HookToolFail        = model.HookToolFail
	HookElicitation     = model.HookElicitation
	HookMessageDelta    = model.HookMessageDelta
	HookReasoningDelta  = model.HookReasoningDelta
	HookToolOutputDelta = model.HookToolOutputDelta
	HookTurnFailed      = model.HookTurnFailed
	HookTerminalInput   = model.HookTerminalInput
	HookIdle            = model.HookIdle
	HookPlanUpdate      = model.HookPlanUpdate
	HookPlanStep        = model.HookPlanStep
	HookSubagentResult  = model.HookSubagentResult
	HookDiffUpdate      = model.HookDiffUpdate
	HookMessageComplete = model.HookMessageComplete
	FailureAuth         = "auth"
	FailureLimit        = model.FailureLimit
	FailureOverloaded   = "overloaded"
	ShellKindShell      = "shell"
	ShellKindMonitor    = "monitor"
)
