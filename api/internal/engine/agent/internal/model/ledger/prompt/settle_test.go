package prompt_test

import (
	"testing"

	ledgerask "github.com/char2cs/crowbar/api/internal/domain/ledger/ask"
	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgerturn "github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func pendingState(
	t *testing.T,
) (
	st ledger.State,
) {
	t.Helper()
	row, err := ledgerrow.NewRow(ledgerrow.KindUserMessage, "U-1", "", ledgerprompt.UserMessage{
		RequestID: "req-1", Text: "hello", Origin: ledgerprompt.OriginCrowbar, Delivery: ledgerprompt.DeliveryRestart, RunnerID: "r1",
	})
	require.NoError(t, err)
	row.Seq = 1
	st.Apply(row)
	return st
}

func kinds(
	rows []ledgerrow.Row,
) (
	kinds []ledgerrow.Kind,
) {
	for _, row := range rows {
		kinds = append(kinds, row.Kind)
	}
	return kinds
}

func TestSettleWrappers_YieldTheRowsOfTheDomainFunctions(t *testing.T) {
	any := func(prompt.Prompt) bool { return true }
	st := pendingState(t)
	cases := []struct {
		name string
		got  func() ([]ledgerrow.Row, error)
		want func() ([]ledgerrow.Row, error)
	}{
		{
			"settle",
			func() (
				[]ledgerrow.Row,
				error,
			) {
				return prompt.Settle(st, any, prompt.ReasonRetracted)
			},
			func() (
				[]ledgerrow.Row,
				error,
			) {
				return ledger.Settle(st, any, ledgerprompt.ReasonRetracted)
			},
		},
		{
			"settle consumed",
			func() (
				[]ledgerrow.Row,
				error,
			) {
				return prompt.SettleConsumed(st, any, prompt.ReasonProviderBuiltin)
			},
			func() (
				[]ledgerrow.Row,
				error,
			) {
				return ledger.SettleConsumed(st, any, ledgerprompt.ReasonProviderBuiltin)
			},
		},
		{
			"settle orphaned",
			func() (
				[]ledgerrow.Row,
				error,
			) {
				return prompt.SettleOrphaned(st, func(string) bool { return false })
			},
			func() (
				[]ledgerrow.Row,
				error,
			) {
				return ledger.SettleOrphaned(st, func(string) bool { return false })
			},
		},
		{
			"end compaction",
			func() (
				[]ledgerrow.Row,
				error,
			) {
				return prompt.EndCompaction(st)
			},
			func() (
				[]ledgerrow.Row,
				error,
			) {
				return ledger.EndCompaction(st)
			},
		},
		{
			"end turn",
			func() (
				[]ledgerrow.Row,
				error,
			) {
				return prompt.EndTurn(st, prompt.TurnStatusDone, "")
			},
			func() (
				[]ledgerrow.Row,
				error,
			) {
				return ledger.EndTurn(st, ledgerturn.StatusDone, "")
			},
		},
		{
			"resolve ask",
			func() (
				[]ledgerrow.Row,
				error,
			) {
				return prompt.ResolveAsk(st, "ask-1", prompt.ResolutionAnswered, nil)
			},
			func() (
				[]ledgerrow.Row,
				error,
			) {
				return ledger.ResolveAsk(st, "ask-1", ledgerask.ResolutionAnswered, nil)
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, gotErr := tc.got()
			want, wantErr := tc.want()

			assert.Equal(t, wantErr, gotErr)
			assert.Equal(t, kinds(want), kinds(got))
		})
	}
}

func TestTakeBackTurn_NamesWhoTookItBack(t *testing.T) {
	ended, err := prompt.TakeBackTurn(ledgerturn.Turn{ID: "T1", RunnerID: "run-1"}, "tb")

	require.NoError(t, err)
	body, err := ledgerrow.DecodeBody[ledgerturn.Ended](ended)
	require.NoError(t, err)
	assert.Equal(t, ledgerturn.Ended{
		Status: string(ledgerturn.StatusInterrupted), Reason: prompt.ReasonRetracted, RunnerID: "run-1", TakeBack: "tb",
	}, body)
}
