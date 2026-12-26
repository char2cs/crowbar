package runtimespec

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
)

const (
	HookSessionStart    = canonical.HookSessionStart
	HookUserPrompt      = canonical.HookUserPrompt
	HookTurnStop        = canonical.HookTurnStop
	HookToolPre         = canonical.HookToolPre
	HookToolPost        = canonical.HookToolPost
	HookSubagentPre     = canonical.HookSubagentPre
	HookSubagentPost    = canonical.HookSubagentPost
	HookNotification    = canonical.HookNotification
	HookWarning         = canonical.HookWarning
	HookPermission      = canonical.HookPermission
	HookCompactPre      = canonical.HookCompactPre
	HookCompactPost     = canonical.HookCompactPost
	HookSessionEnd      = canonical.HookSessionEnd
	HookTelemetry       = canonical.HookTelemetry
	HookToolFail        = canonical.HookToolFail
	HookElicitation     = canonical.HookElicitation
	HookMessageDelta    = canonical.HookMessageDelta
	HookReasoningDelta  = canonical.HookReasoningDelta
	HookToolOutputDelta = canonical.HookToolOutputDelta
	HookTurnFailed      = canonical.HookTurnFailed
	HookTerminalInput   = canonical.HookTerminalInput
	HookIdle            = canonical.HookIdle
	HookPlanUpdate      = canonical.HookPlanUpdate
	HookPlanStep        = canonical.HookPlanStep
	HookSubagentResult  = canonical.HookSubagentResult
	HookDiffUpdate      = canonical.HookDiffUpdate
	HookMessageComplete = canonical.HookMessageComplete
	FailureAuth         = "auth"
	FailureLimit        = canonical.FailureLimit
	FailureOverloaded   = "overloaded"
	ShellKindShell      = "shell"
	ShellKindMonitor    = "monitor"
)
