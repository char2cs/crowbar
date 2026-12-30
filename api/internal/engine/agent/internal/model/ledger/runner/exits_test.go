package runner_test

import (
	"testing"

	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgerrunner "github.com/char2cs/crowbar/api/internal/domain/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
)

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

func TestExitWrappers_YieldTheRowsOfTheDomainFunctions(t *testing.T) {
	var st ledger.State
	exited := ledgerrunner.Exited{RunnerID: "r1", Reason: "exited"}
	cases := []struct {
		name string
		got  func() ([]ledgerrow.Row, error)
		want func() ([]ledgerrow.Row, error)
	}{
		{
			"announce",
			func() (
				[]ledgerrow.Row,
				error,
			) {
				return runner.Announce(st, "claude", "s-1", "owner", "relay", nil)
			},
			func() (
				[]ledgerrow.Row,
				error,
			) {
				return ledger.Announce(st, "claude", "s-1", "owner", "relay", nil)
			},
		},
		{
			"announce cleared",
			func() (
				[]ledgerrow.Row,
				error,
			) {
				return runner.AnnounceCleared(st, "claude", "s-1")
			},
			func() (
				[]ledgerrow.Row,
				error,
			) {
				return ledger.AnnounceCleared(st, "claude", "s-1")
			},
		},
		{
			"exit",
			func() (
				[]ledgerrow.Row,
				error,
			) {
				return runner.Exit(st, exited, "exited")
			},
			func() (
				[]ledgerrow.Row,
				error,
			) {
				return ledger.Exit(st, exited, "exited")
			},
		},
		{
			"leave",
			func() (
				[]ledgerrow.Row,
				error,
			) {
				return runner.Leave(st, "r1", func(string) bool { return false })
			},
			func() (
				[]ledgerrow.Row,
				error,
			) {
				return ledger.Leave(st, "r1", func(string) bool { return false })
			},
		},
		{
			"lose",
			func() (
				[]ledgerrow.Row,
				error,
			) {
				return runner.Lose(st, "claude", "s-1", "refused", "r1")
			},
			func() (
				[]ledgerrow.Row,
				error,
			) {
				return ledger.Lose(st, "claude", "s-1", "refused", "r1")
			},
		},
		{
			"move away",
			func() (
				[]ledgerrow.Row,
				error,
			) {
				return runner.MoveAway(st, "claude", "s-1", "t2", "r1")
			},
			func() (
				[]ledgerrow.Row,
				error,
			) {
				return ledger.MoveAway(st, "claude", "s-1", "t2", "r1")
			},
		},
		{
			"stop",
			func() (
				[]ledgerrow.Row,
				error,
			) {
				return runner.Stop(st, "diff", "interrupted", turn.ReasonStopped)
			},
			func() (
				[]ledgerrow.Row,
				error,
			) {
				return ledger.Stop(st, "diff", "interrupted", turn.ReasonStopped)
			},
		},
		{
			"stopping",
			func() (
				[]ledgerrow.Row,
				error,
			) {
				return runner.Stopping(st, turn.ReasonStopped)
			},
			func() (
				[]ledgerrow.Row,
				error,
			) {
				return ledger.Stopping(st, turn.ReasonStopped)
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, gotErr := tc.got()
			want, wantErr := tc.want()

			assert.Equal(t, wantErr, gotErr)
			require.Equal(t, kinds(want), kinds(got))
		})
	}
}
