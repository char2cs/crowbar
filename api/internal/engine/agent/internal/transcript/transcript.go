package transcript

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func Map(
	st ledger.State,
	ev model.CanonicalEvent,
	src RowSource,
	refs PayloadRefs,
) (
	rows []ledger.Row,
	fx RowEffects,
	err error,
) {
	if src.Scope != "" {
		return mapNested(st, ev, src, refs)
	}
	mapper, ok := mapperFor(ev.Kind)
	if !ok {
		return nil, RowEffects{}, nil
	}
	opened, err := unannouncedTurn(st, ev.TurnID, src)
	if err != nil {
		return nil, RowEffects{}, err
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
	ev model.CanonicalEvent,
	src RowSource,
	refs PayloadRefs,
) (
	rows []ledger.Row,
	fx RowEffects,
	err error,
) {
	rows, fx, err = mapper(st, ev, src, refs)
	if err != nil {
		return rows, fx, err
	}
	dropped, err := unreportedShellRows(st, ev.Tasks)
	rows = append(rows, dropped...)
	if err != nil || !endsText(ev.Kind) {
		return rows, fx, err
	}
	said, err := textBefore(st, ev, src)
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
