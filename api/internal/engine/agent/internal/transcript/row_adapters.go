package transcript

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/fact"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/row"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/stop"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/turn"
)

func withoutRefs(
	mapper func(ledger.State, model.CanonicalEvent, row.Source) ([]ledger.Row, row.Effects, error),
) rowMapper {
	return func(
		st ledger.State,
		ev model.CanonicalEvent,
		src row.Source,
		_ payload.Refs,
	) (
		[]ledger.Row,
		row.Effects,
		error,
	) {
		return mapper(st, ev, src)
	}
}

func rowsOnly(
	mapper func(ledger.State, model.CanonicalEvent, row.Source) ([]ledger.Row, error),
) rowMapper {
	return func(
		st ledger.State,
		ev model.CanonicalEvent,
		src row.Source,
		_ payload.Refs,
	) (
		[]ledger.Row,
		row.Effects,
		error,
	) {
		rows, err := mapper(st, ev, src)
		return rows, row.Effects{}, err
	}
}

func scoped(
	mapper func(ledger.State, model.CanonicalEvent, row.Source, string) ([]ledger.Row, row.Effects, error),
) rowMapper {
	return func(
		st ledger.State,
		ev model.CanonicalEvent,
		src row.Source,
		_ payload.Refs,
	) (
		[]ledger.Row,
		row.Effects,
		error,
	) {
		return mapper(st, ev, src, turn.SubagentScope(ev))
	}
}

func scopedRows(
	mapper func(ledger.State, model.CanonicalEvent, row.Source, string) ([]ledger.Row, error),
) rowMapper {
	return func(
		st ledger.State,
		ev model.CanonicalEvent,
		src row.Source,
		_ payload.Refs,
	) (
		[]ledger.Row,
		row.Effects,
		error,
	) {
		rows, err := mapper(st, ev, src, turn.SubagentScope(ev))
		return rows, row.Effects{}, err
	}
}

func mapSaid(
	marker string,
) rowMapper {
	return func(
		st ledger.State,
		ev model.CanonicalEvent,
		_ row.Source,
		_ payload.Refs,
	) (
		[]ledger.Row,
		row.Effects,
		error,
	) {
		rowValue, err := ledger.NewRow(ledger.KindMarker, turn.RunningTurn(st), "", ledger.Marker{Kind: marker, Detail: ev.Message})
		return []ledger.Row{rowValue}, row.Effects{}, err
	}
}

func mapIdleEvent(
	st ledger.State,
	_ model.CanonicalEvent,
	src row.Source,
	_ payload.Refs,
) (
	[]ledger.Row,
	row.Effects,
	error,
) {
	return stop.MapIdle(st, src)
}

func mapToolCall(
	st ledger.State,
	ev model.CanonicalEvent,
	src row.Source,
	refs payload.Refs,
) (
	[]ledger.Row,
	row.Effects,
	error,
) {
	rows, err := fact.MapTool(st, ev, src, turn.SubagentScope(ev), refs)
	return rows, row.Effects{}, err
}
