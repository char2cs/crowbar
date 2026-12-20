package prompt_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func pendingState(
	t *testing.T,
) ledger.State {
	t.Helper()
	row, err := ledger.NewRow(ledger.KindUserMessage, "U-1", "", ledger.UserMessage{
		RequestID: "req-1", Text: "hello", Origin: ledger.OriginCrowbar, Delivery: ledger.DeliveryRestart, RunnerID: "r1",
	})
	require.NoError(t, err)
	row.Seq = 1
	var st ledger.State
	st.Apply(row)
	return st
}

func kinds(
	rows []ledger.Row,
) (
	kinds []ledger.Kind,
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
		got  func() ([]ledger.Row, error)
		want func() ([]ledger.Row, error)
	}{
		{
			"settle",
			func() (
				[]ledger.Row,
				error,
			) {
				return prompt.Settle(st, any, prompt.ReasonRetracted)
			},
			func() (
				[]ledger.Row,
				error,
			) {
				return ledger.Settle(st, any, ledger.ReasonRetracted)
			},
		},
		{
			"settle consumed",
			func() (
				[]ledger.Row,
				error,
			) {
				return prompt.SettleConsumed(st, any, prompt.ReasonProviderBuiltin)
			},
			func() (
				[]ledger.Row,
				error,
			) {
				return ledger.SettleConsumed(st, any, ledger.ReasonProviderBuiltin)
			},
		},
		{
			"settle orphaned",
			func() (
				[]ledger.Row,
				error,
			) {
				return prompt.SettleOrphaned(st, func(string) bool { return false })
			},
			func() (
				[]ledger.Row,
				error,
			) {
				return ledger.SettleOrphaned(st, func(string) bool { return false })
			},
		},
		{
			"end compaction",
			func() (
				[]ledger.Row,
				error,
			) {
				return prompt.EndCompaction(st)
			},
			func() (
				[]ledger.Row,
				error,
			) {
				return ledger.EndCompaction(st)
			},
		},
		{
			"end turn",
			func() (
				[]ledger.Row,
				error,
			) {
				return prompt.EndTurn(st, prompt.TurnStatusDone, "")
			},
			func() (
				[]ledger.Row,
				error,
			) {
				return ledger.EndTurn(st, ledger.TurnStatusDone, "")
			},
		},
		{
			"resolve ask",
			func() (
				[]ledger.Row,
				error,
			) {
				return prompt.ResolveAsk(st, "ask-1", prompt.ResolutionAnswered, nil)
			},
			func() (
				[]ledger.Row,
				error,
			) {
				return ledger.ResolveAsk(st, "ask-1", ledger.ResolutionAnswered, nil)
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
