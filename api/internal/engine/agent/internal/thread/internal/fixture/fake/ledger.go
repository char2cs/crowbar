package fake

import (
	"context"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type Ledger struct {
	mu     sync.Mutex
	States map[string]ledger.State
	seq    int64
}

func (l *Ledger) Do(
	_ context.Context,
	id string,
	decide func(ledger.State) ([]ledger.Row, error),
) (
	[]ledger.Row,
	ledger.State,
	error,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	rows, err := decide(l.States[id].Clone())
	if err != nil {
		return nil, ledger.State{}, err
	}
	return rows, l.appendLocked(id, rows), nil
}

func (l *Ledger) Append(
	_ context.Context,
	id string,
	rows ...ledger.Row,
) (
	[]ledger.Row,
	ledger.State,
	error,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return rows, l.appendLocked(id, rows), nil
}

func (l *Ledger) State(
	_ context.Context,
	id string,
) (
	ledger.State,
	error,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.States[id].Clone(), nil
}

func (l *Ledger) appendLocked(
	id string,
	rows []ledger.Row,
) ledger.State {
	state := l.States[id].Clone()
	for _, row := range rows {
		l.seq++
		row.Seq = l.seq
		state.Apply(row)
	}
	l.States[id] = state
	return state
}
