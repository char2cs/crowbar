package carrier_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/carrier"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type pendingLedger struct {
	ledgerport.Ledger
	state ledger.State
}

func (p pendingLedger) State(
	context.Context,
	string,
) (
	ledger.State,
	error,
) {
	return p.state, nil
}

type displacement struct {
	events    []string
	retaken   bool
	idleErr   error
	pendingTo ledger.State
}

func (d *displacement) displacer() carrier.Displacer {
	return carrier.NewDisplacer(carrier.DisplacerDeps{
		Ledger: pendingLedger{state: d.pendingTo},
		ByThread: func(string) (
			model.Runner,
			bool,
		) {
			return model.Runner{ID: "r2"}, d.retaken
		},
		InTurnOrder: func(
			_ string,
			run func(),
		) {
			run()
		},
		MarkDisplaced: func(string) { d.events = append(d.events, "mark") },
		QuitOutgoing: func(
			context.Context,
			string,
		) error {
			d.events = append(d.events, "quit")
			return nil
		},
		RequireIdle: func(
			context.Context,
			string,
			string,
		) error {
			return d.idleErr
		},
		Resolve: func(
			_ context.Context,
			_ string,
			provider string,
			_ model.Runner,
			_ *mapping.AliasDescriptor,
		) (
			delivery.Plan[*mapping.AliasDescriptor],
			error,
		) {
			d.events = append(d.events, "resolve")
			return delivery.Plan[*mapping.AliasDescriptor]{Provider: provider}, nil
		},
	})
}

func pending(
	t *testing.T,
) (
	st ledger.State,
) {
	t.Helper()
	row, err := ledger.NewRow(ledger.KindUserMessage, "U-1", "", prompt.UserMessage{
		RequestID: requestID, Text: "hello", Origin: prompt.OriginCrowbar, Delivery: prompt.DeliveryRestart,
	})
	require.NoError(t, err)
	row.Seq = 1
	st.Apply(row)
	return st
}

func displace(
	t *testing.T,
	d *displacement,
	outgoing string,
) (
	delivery.Plan[*mapping.AliasDescriptor],
	error,
) {
	t.Helper()
	held, _, err := lease.NewHolds(exclusion.NewLocks(), exclusion.NewParks()).Acquire(t.Context(), threadID)
	require.NoError(t, err)
	defer held.Release()
	sending := submission.Request[*mapping.AliasDescriptor]{ID: requestID, Record: record.Record{ID: threadID}}
	planned := delivery.Plan[*mapping.AliasDescriptor]{Provider: "claude", Outgoing: model.Runner{ID: outgoing}}
	return d.displacer().Displace(t.Context(), held, sending, planned)
}

func TestDisplacerDisplace_MarksTheOutgoingRunnerAndQuitsItBeforeReplanning(t *testing.T) {
	d := &displacement{pendingTo: pending(t)}

	got, err := displace(t, d, "r1")

	require.NoError(t, err)
	assert.Equal(t, []string{"mark", "quit", "resolve"}, d.events)
	assert.Equal(t, "claude", got.Provider)
}

func TestDisplacerDisplace_WithNoOutgoingRunnerChangesNothing(t *testing.T) {
	d := &displacement{}

	got, err := displace(t, d, "")

	require.NoError(t, err)
	assert.Empty(t, d.events)
	assert.Equal(t, "claude", got.Provider)
}

func TestDisplacerDisplace_IsBusyWhenARunnerRetakesTheThreadWhileTheOutgoingOneQuits(t *testing.T) {
	d := &displacement{pendingTo: pending(t), retaken: true}

	_, err := displace(t, d, "r1")

	require.ErrorIs(t, err, submission.ErrBusy)
	assert.NotContains(t, d.events, "resolve")
}

func TestDisplacerDisplace_IsBusyWhenThePromptWasSettledWhileTheOutgoingOneQuit(t *testing.T) {
	d := &displacement{}

	_, err := displace(t, d, "r1")

	require.ErrorIs(t, err, submission.ErrBusy)
}

func TestDisplacerDisplace_PassesTheRefusalOfARunnerThatIsNotIdle(t *testing.T) {
	d := &displacement{pendingTo: pending(t), idleErr: submission.ErrBusy}

	_, err := displace(t, d, "r1")

	require.ErrorIs(t, err, submission.ErrBusy)
	assert.Empty(t, d.events)
}
