package finish_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/finish"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"
)

var errDown = errors.New("down")

type handedLedger struct {
	ledgerport.Ledger
	joined  bool
	typedTo string
	err     error
}

func (l handedLedger) State(
	context.Context,
	string,
) (
	st ledger.State,
	err error,
) {
	if !l.joined && l.typedTo == "" {
		return ledger.State{}, l.err
	}
	message, err := ledgerrow.NewRow(ledgerrow.KindUserMessage, "U-1", "", ledgerprompt.UserMessage{
		RequestID: "r1", Text: "next", Origin: ledgerprompt.OriginCrowbar, Delivery: ledgerprompt.DeliveryType, RunnerID: l.typedTo,
	})
	if err != nil || !l.joined {
		return ledger.Fold("t1", []ledgerrow.Row{message}), err
	}
	settled, err := ledgerrow.NewRow(ledgerrow.KindPromptSettled, "", "", ledgerprompt.Settled{RequestID: "r1", Consumed: true, Reason: ledgerprompt.ReasonJoinedTurn})
	return ledger.Fold("t1", []ledgerrow.Row{message, settled}), err
}

type shippedDescriptors struct{ err error }

func (s shippedDescriptors) Get(
	context.Context,
	string,
) (
	*descriptor.Descriptor,
	error,
) {
	return &descriptor.Descriptor{}, s.err
}

type screens struct {
	working bool
	err     error
	awaited *int
}

func (s screens) AtWork(
	*descriptor.Descriptor,
	string,
) bool {
	return s.working
}

func (s screens) AwaitRest(
	context.Context,
	*descriptor.Descriptor,
	string,
) error {
	*s.awaited++
	return s.err
}

func only(
	runner model.Runner,
) func(string) (
	model.Runner,
	bool,
) {
	return func(string) (
		model.Runner,
		bool,
	) {
		return runner, runner.ID != ""
	}
}

func TestFinish_WaitsOnlyForACLIThatWasHandedSomething(t *testing.T) {
	inTerminal := model.Runner{ID: "r1", TerminalSession: "s1"}
	tests := []struct {
		name    string
		ledger  handedLedger
		runner  model.Runner
		lookup  error
		screen  error
		owed    bool
		awaited int
		wantErr error
	}{
		{name: "handed a message", ledger: handedLedger{joined: true}, runner: inTerminal, owed: true, awaited: 1},
		{name: "typed a message it has not told of yet", ledger: handedLedger{typedTo: "r1"}, runner: inTerminal, owed: true, awaited: 1},
		{name: "a message typed to the CLI before it", ledger: handedLedger{typedTo: "r0"}, runner: inTerminal},
		{name: "handed nothing", runner: inTerminal},
		{name: "no CLI in a terminal", ledger: handedLedger{joined: true}},
		{name: "the CLI ends meanwhile", ledger: handedLedger{joined: true}, runner: inTerminal, screen: terminal.ErrSessionNotFound, owed: true, awaited: 1},
		{name: "the wait is stopped", ledger: handedLedger{joined: true}, runner: inTerminal, screen: context.Canceled, owed: true, awaited: 1, wantErr: context.Canceled},
		{name: "an unreadable ledger", ledger: handedLedger{err: errDown}, runner: inTerminal, wantErr: errDown},
		{name: "an unknown provider", ledger: handedLedger{joined: true}, runner: inTerminal, lookup: errDown, wantErr: errDown},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			awaited := 0
			finished := finish.New(tc.ledger, only(tc.runner), shippedDescriptors{err: tc.lookup}, screens{working: true, err: tc.screen, awaited: &awaited})

			assert.Equal(t, tc.owed, finished.Owed(t.Context(), "t1"))
			require.ErrorIs(t, finished.Await(t.Context(), "t1"), tc.wantErr)
			assert.Equal(t, tc.awaited, awaited)
		})
	}
}
