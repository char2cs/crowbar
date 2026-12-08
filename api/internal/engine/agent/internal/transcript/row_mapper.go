package transcript

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type rowMapper func(
	ledger.State,
	model.CanonicalEvent,
	RowSource,
	PayloadRefs,
) (
	[]ledger.Row,
	RowEffects,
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
		return withoutRefs(mapText), true
	case model.HookNotification:
		return mapSaid(ledger.MarkerNotification), true
	case model.HookWarning:
		return mapSaid(ledger.MarkerWarning), true
	case model.HookCompactPre, model.HookCompactPost:
		return rowsOnly(mapCompaction), true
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
		return mapPromptEvent, true
	case model.HookTurnStop:
		return withoutRefs(mapStop), true
	case model.HookTurnFailed:
		return withoutRefs(mapFailure), true
	case model.HookIdle:
		return mapIdleEvent, true
	case model.HookSubagentResult:
		return rowsOnly(mapHandBack), true
	case model.HookSubagentPre, model.HookSubagentPost:
		return rowsOnly(mapSubagent), true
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
		return mapTerminalInput, true
	case model.HookPermission, model.HookElicitation:
		return scoped(mapAsk), true
	case model.HookPlanUpdate:
		return scopedRows(mapPlan), true
	case model.HookPlanStep:
		return scopedRows(mapPlanStep), true
	}
	return nil, false
}
