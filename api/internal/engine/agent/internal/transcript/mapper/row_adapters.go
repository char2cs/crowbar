package mapper

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/mapper/event"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/mapper/stop"
)

func withoutRefs(
	mapper func(ledger.State, canonical.Event, ingest.Source) ([]ledger.Row, ingest.Effects, error),
) rowMapper {
	return func(
		st ledger.State,
		ev canonical.Event,
		src ingest.Source,
		_ ingest.Refs,
	) (
		[]ledger.Row,
		ingest.Effects,
		error,
	) {
		return mapper(st, ev, src)
	}
}

func rowsOnly(
	mapper func(ledger.State, canonical.Event, ingest.Source) ([]ledger.Row, error),
) rowMapper {
	return func(
		st ledger.State,
		ev canonical.Event,
		src ingest.Source,
		_ ingest.Refs,
	) (
		[]ledger.Row,
		ingest.Effects,
		error,
	) {
		rows, err := mapper(st, ev, src)
		return rows, ingest.Effects{}, err
	}
}

func scoped(
	mapper func(ledger.State, canonical.Event, ingest.Source, string) ([]ledger.Row, ingest.Effects, error),
) rowMapper {
	return func(
		st ledger.State,
		ev canonical.Event,
		src ingest.Source,
		_ ingest.Refs,
	) (
		[]ledger.Row,
		ingest.Effects,
		error,
	) {
		return mapper(st, ev, src, ingest.SubagentScope(ev))
	}
}

func scopedRows(
	mapper func(ledger.State, canonical.Event, ingest.Source, string) ([]ledger.Row, error),
) rowMapper {
	return func(
		st ledger.State,
		ev canonical.Event,
		src ingest.Source,
		_ ingest.Refs,
	) (
		[]ledger.Row,
		ingest.Effects,
		error,
	) {
		rows, err := mapper(st, ev, src, ingest.SubagentScope(ev))
		return rows, ingest.Effects{}, err
	}
}

func mapSaid(
	marker string,
) rowMapper {
	return func(
		st ledger.State,
		ev canonical.Event,
		_ ingest.Source,
		_ ingest.Refs,
	) (
		[]ledger.Row,
		ingest.Effects,
		error,
	) {
		rowValue, err := ledger.NewRow(ledger.KindMarker, ingest.RunningTurn(st), "", session.Marker{Kind: marker, Detail: ev.Message})
		return []ledger.Row{rowValue}, ingest.Effects{}, err
	}
}

func mapIdleEvent(
	st ledger.State,
	ev canonical.Event,
	src ingest.Source,
	_ ingest.Refs,
) (
	[]ledger.Row,
	ingest.Effects,
	error,
) {
	return stop.MapIdle(st, ev, src)
}

func mapToolCall(
	st ledger.State,
	ev canonical.Event,
	src ingest.Source,
	refs ingest.Refs,
) (
	[]ledger.Row,
	ingest.Effects,
	error,
) {
	rows, err := event.MapTool(st, ev, src, ingest.SubagentScope(ev), refs)
	return rows, ingest.Effects{}, err
}
