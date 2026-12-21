package transcript

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/fact"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/row"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/shell"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/stop"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/subagent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/turn"
)

type rowMapper func(
	modelledger.State,
	canonical.Event,
	row.Source,
	payload.Refs,
) (
	[]modelledger.Row,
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
	case canonical.HookMessageDelta, canonical.HookMessageComplete, canonical.HookReasoningDelta,
		canonical.HookToolOutputDelta, canonical.HookDiffUpdate:
		return withoutRefs(fact.MapText), true
	case canonical.HookNotification:
		return mapSaid(ledger.MarkerNotification), true
	case canonical.HookWarning:
		return mapSaid(session.MarkerWarning), true
	case canonical.HookCompactPre, canonical.HookCompactPost:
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
	case canonical.HookUserPrompt:
		return turn.MapPromptEvent, true
	case canonical.HookTurnStop:
		return withoutRefs(stop.MapStop), true
	case canonical.HookTurnFailed:
		return withoutRefs(stop.MapFailure), true
	case canonical.HookIdle:
		return mapIdleEvent, true
	case canonical.HookSubagentResult:
		return rowsOnly(subagent.MapHandBack), true
	case canonical.HookSubagentPre, canonical.HookSubagentPost:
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
	case canonical.HookToolPre, canonical.HookToolPost, canonical.HookToolFail:
		return mapToolCall, true
	case canonical.HookTerminalInput:
		return shell.MapTerminalInput, true
	case canonical.HookPermission, canonical.HookElicitation:
		return scoped(fact.MapAsk), true
	case canonical.HookPlanUpdate:
		return scopedRows(fact.MapPlan), true
	case canonical.HookPlanStep:
		return scopedRows(fact.MapPlanStep), true
	}
	return nil, false
}
