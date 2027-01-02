package inquiry_test

import (
	"context"
	"testing"
	"testing/synctest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerqueue "github.com/char2cs/crowbar/api/internal/domain/ledger/queue"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/inquiry"
	port "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type stateLedger struct {
	port.Ledger

	state ledger.State
}

func (l *stateLedger) State(
	context.Context,
	string,
) (
	ledger.State,
	error,
) {
	return l.state, nil
}

func (l *stateLedger) queue(
	t *testing.T,
	requestID string,
) {
	t.Helper()
	row, err := ledgerrow.NewRow(ledgerrow.KindPromptQueued, "", "", ledgerqueue.Message{RequestID: requestID, Text: "one"})
	require.NoError(t, err)
	l.state.Apply(row)
}

func TestInquirerOutcomes_AnswersEachRequest(t *testing.T) {
	held := &stateLedger{}
	held.queue(t, "r1")

	outcomes, err := inquiry.New(inquiry.NewFlights(), held).Outcomes(t.Context(), "t1", []string{"r1", "r2"})

	require.NoError(t, err)
	assert.Equal(t, map[string]ledgerprompt.Outcome{
		"r1": {State: ledgerprompt.FateWaiting},
		"r2": {State: ledgerprompt.FateUnknown},
	}, outcomes)
}

func TestInquirerOutcomes_WaitsForASendThatIsStillUnderWay(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		held, flights := &stateLedger{}, inquiry.NewFlights()
		leave := flights.Enter("t1", "r1")
		answers := make(chan map[string]ledgerprompt.Outcome, 1)
		go func() {
			outcomes, _ := inquiry.New(flights, held).Outcomes(t.Context(), "t1", []string{"r1"})
			answers <- outcomes
		}()
		synctest.Wait()
		assert.Empty(t, answers)

		held.queue(t, "r1")
		leave()

		assert.Equal(t, ledgerprompt.FateWaiting, (<-answers)["r1"].State)
	})
}

func TestInquirerOutcomes_SaysNothingWhenTheAskerLeavesFirst(t *testing.T) {
	flights := inquiry.NewFlights()
	defer flights.Enter("t1", "r1")()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := inquiry.New(flights, &stateLedger{}).Outcomes(ctx, "t1", []string{"r1"})

	require.ErrorIs(t, err, context.Canceled)
}
