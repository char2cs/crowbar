package transcript

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/fact"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/row"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/shell"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/stop"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/subagent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/turn"
)

type rowMapper func(
	ledger.State,
	model.CanonicalEvent,
	row.Source,
	payload.Refs,
) (
	[]ledger.Row,
	row.Effects,
	error,
)

func Records(
	kind string,
) bool {
	_, ok := mapperFor(kind)
	return ok
}

func mapperFor(
	kind string,
) (
	rowMapper,
	bool,
) {
	if mapper, ok := textMappers(kind); ok {
		return mapper, true
	}
	if mapper, ok := turnMappers(kind); ok {
		return mapper, true
	}
	return callMappers(kind)
}

func textMappers(
	kind string,
) (
	rowMapper,
	bool,
) {
	switch kind {
	case model.HookMessageDelta, model.HookMessageComplete, model.HookReasoningDelta,
		model.HookToolOutputDelta, model.HookDiffUpdate:
		return withoutRefs(fact.MapText), true
	case model.HookNotification:
		return mapSaid(ledger.MarkerNotification), true
	case model.HookWarning:
		return mapSaid(ledger.MarkerWarning), true
	case model.HookCompactPre, model.HookCompactPost:
		return rowsOnly(stop.MapCompaction), true
	}
	return nil, false
}

func turnMappers(
	kind string,
) (
	rowMapper,
	bool,
) {
	switch kind {
	case model.HookUserPrompt:
		return turn.MapPromptEvent, true
	case model.HookTurnStop:
		return withoutRefs(stop.MapStop), true
	case model.HookTurnFailed:
		return withoutRefs(stop.MapFailure), true
	case model.HookIdle:
		return mapIdleEvent, true
	case model.HookSubagentResult:
		return rowsOnly(subagent.MapHandBack), true
	case model.HookSubagentPre, model.HookSubagentPost:
		return rowsOnly(subagent.MapSubagent), true
	}
	return nil, false
}

func callMappers(
	kind string,
) (
	rowMapper,
	bool,
) {
	switch kind {
	case model.HookToolPre, model.HookToolPost, model.HookToolFail:
		return mapToolCall, true
	case model.HookTerminalInput:
		return shell.MapTerminalInput, true
	case model.HookPermission, model.HookElicitation:
		return scoped(fact.MapAsk), true
	case model.HookPlanUpdate:
		return scopedRows(fact.MapPlan), true
	case model.HookPlanStep:
		return scopedRows(fact.MapPlanStep), true
	}
	return nil, false
}
