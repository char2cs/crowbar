package haltfix

import (
	"context"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

type FakeStopEnder struct {
	mu        sync.Mutex
	Marked    []string
	Retired   []string
	MarkOK    bool
	RetireErr error
}

func (e *FakeStopEnder) MarkEnding(
	runner model.Runner,
	cause string,
) (
	<-chan struct{},
	bool,
) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.Marked = append(e.Marked, runner.ID+"/"+cause)
	return nil, e.MarkOK
}

func (e *FakeStopEnder) Retire(
	_ context.Context,
	runner model.Runner,
	cause string,
) (
	<-chan struct{},
	error,
) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.Retired = append(e.Retired, runner.ID+"/"+cause)
	return nil, e.RetireErr
}

type FakeStopTurns struct{}

func (FakeStopTurns) LiveDiff(
	_ string,
	_ string,
) string {
	return "diff"
}

type FakeStopMoves struct {
	Err     error
	Reasons []string
}

func (m *FakeStopMoves) CancelPending(
	_ ledger.State,
	reason string,
) (
	[]ledger.Row,
	error,
) {
	m.Reasons = append(m.Reasons, reason)
	return nil, m.Err
}
