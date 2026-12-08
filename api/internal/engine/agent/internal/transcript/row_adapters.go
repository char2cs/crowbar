package transcript

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func withoutRefs(
	mapper func(ledger.State, model.CanonicalEvent, RowSource) ([]ledger.Row, RowEffects, error),
) rowMapper {
	return func(
		st ledger.State,
		ev model.CanonicalEvent,
		src RowSource,
		_ PayloadRefs,
	) (
		[]ledger.Row,
		RowEffects,
		error,
	) {
		return mapper(st, ev, src)
	}
}

func rowsOnly(
	mapper func(ledger.State, model.CanonicalEvent, RowSource) ([]ledger.Row, error),
) rowMapper {
	return func(
		st ledger.State,
		ev model.CanonicalEvent,
		src RowSource,
		_ PayloadRefs,
	) (
		[]ledger.Row,
		RowEffects,
		error,
	) {
		rows, err := mapper(st, ev, src)
		return rows, RowEffects{}, err
	}
}

func scoped(
	mapper func(ledger.State, model.CanonicalEvent, RowSource, string) ([]ledger.Row, RowEffects, error),
) rowMapper {
	return func(
		st ledger.State,
		ev model.CanonicalEvent,
		src RowSource,
		_ PayloadRefs,
	) (
		[]ledger.Row,
		RowEffects,
		error,
	) {
		return mapper(st, ev, src, subagentScope(ev))
	}
}

func scopedRows(
	mapper func(ledger.State, model.CanonicalEvent, RowSource, string) ([]ledger.Row, error),
) rowMapper {
	return func(
		st ledger.State,
		ev model.CanonicalEvent,
		src RowSource,
		_ PayloadRefs,
	) (
		[]ledger.Row,
		RowEffects,
		error,
	) {
		rows, err := mapper(st, ev, src, subagentScope(ev))
		return rows, RowEffects{}, err
	}
}

func mapSaid(
	marker string,
) rowMapper {
	return func(
		st ledger.State,
		ev model.CanonicalEvent,
		_ RowSource,
		_ PayloadRefs,
	) (
		[]ledger.Row,
		RowEffects,
		error,
	) {
		row, err := ledger.NewRow(ledger.KindMarker, runningTurn(st), "", ledger.Marker{Kind: marker, Detail: ev.Message})
		return []ledger.Row{row}, RowEffects{}, err
	}
}

func mapIdleEvent(
	st ledger.State,
	_ model.CanonicalEvent,
	src RowSource,
	_ PayloadRefs,
) (
	[]ledger.Row,
	RowEffects,
	error,
) {
	return mapIdle(st, src)
}

func mapToolCall(
	st ledger.State,
	ev model.CanonicalEvent,
	src RowSource,
	refs PayloadRefs,
) (
	[]ledger.Row,
	RowEffects,
	error,
) {
	rows, err := mapTool(st, ev, src, subagentScope(ev), refs)
	return rows, RowEffects{}, err
}
