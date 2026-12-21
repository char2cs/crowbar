package transcript

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/fact"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/shell"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/stop"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/turn"
)

func Map(
	st ledger.State,
	ev canonical.Event,
	src ingest.Source,
	refs ingest.Refs,
) (
	rows []ledger.Row,
	fx ingest.Effects,
	err error,
) {
	if src.Scope != "" {
		return fact.MapNested(st, ev, src, refs)
	}
	mapper, ok := mapperFor(ev.Kind)
	if !ok {
		return nil, ingest.Effects{}, nil
	}
	opened, err := turn.UnannouncedTurn(st, ev.TurnID, src)
	if err != nil {
		return nil, ingest.Effects{}, err
	}
	if len(opened) == 0 {
		return mapWith(mapper, st, ev, src, refs)
	}
	rows, fx, err = mapWith(mapper, applied(st, opened), ev, src, refs)
	return append(opened, rows...), fx, err
}

func mapWith(
	mapper rowMapper,
	st ledger.State,
	ev canonical.Event,
	src ingest.Source,
	refs ingest.Refs,
) (
	rows []ledger.Row,
	fx ingest.Effects,
	err error,
) {
	rows, fx, err = mapper(st, ev, src, refs)
	if err != nil {
		return rows, fx, err
	}
	dropped, err := shell.UnreportedShellRows(st, ev.Tasks)
	rows = append(rows, dropped...)
	if err != nil || !stop.EndsText(ev.Kind) {
		return rows, fx, err
	}
	said, err := stop.TextBefore(st, ev, src)
	return append(said, rows...), fx, err
}

func applied(
	st ledger.State,
	rows []ledger.Row,
) ledger.State {
	next := st.Clone()
	for _, row := range rows {
		next.Apply(row)
	}
	return next
}
