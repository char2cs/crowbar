package transcript

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/hook"
)

type rowMapper func(
	ledger.State,
	canonical.Event,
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
	case hook.MessageDelta, hook.MessageComplete, hook.ReasoningDelta,
		hook.ToolOutputDelta, hook.DiffUpdate:
		return withoutRefs(mapText), true
	case hook.Notification:
		return mapSaid(ledger.MarkerNotification), true
	case hook.Warning:
		return mapSaid(ledger.MarkerWarning), true
	case hook.CompactPre, hook.CompactPost:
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
	case hook.UserPrompt:
		return mapPromptEvent, true
	case hook.TurnStop:
		return withoutRefs(mapStop), true
	case hook.TurnFailed:
		return withoutRefs(mapFailure), true
	case hook.Idle:
		return mapIdleEvent, true
	case hook.SubagentResult:
		return rowsOnly(mapHandBack), true
	case hook.SubagentPre, hook.SubagentPost:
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
	case hook.ToolPre, hook.ToolPost, hook.ToolFail:
		return mapToolCall, true
	case hook.TerminalInput:
		return mapTerminalInput, true
	case hook.Permission, hook.Elicitation:
		return scoped(mapAsk), true
	case hook.PlanUpdate:
		return scopedRows(mapPlan), true
	case hook.PlanStep:
		return scopedRows(mapPlanStep), true
	}
	return nil, false
}
