package runner_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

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

func TestExitWrappers_YieldTheRowsOfTheDomainFunctions(t *testing.T) {
	var st ledger.State
	exited := ledger.RunnerExited{RunnerID: "r1", Reason: "exited"}
	cases := []struct {
		name string
		got  func() ([]ledger.Row, error)
		want func() ([]ledger.Row, error)
	}{
		{
			"announce",
			func() (
				[]ledger.Row,
				error,
			) {
				return runner.Announce(st, "claude", "s-1", "owner", "relay", nil)
			},
			func() (
				[]ledger.Row,
				error,
			) {
				return ledger.Announce(st, "claude", "s-1", "owner", "relay", nil)
			},
		},
		{
			"announce cleared",
			func() (
				[]ledger.Row,
				error,
			) {
				return runner.AnnounceCleared(st, "claude", "s-1")
			},
			func() (
				[]ledger.Row,
				error,
			) {
				return ledger.AnnounceCleared(st, "claude", "s-1")
			},
		},
		{
			"exit",
			func() (
				[]ledger.Row,
				error,
			) {
				return runner.Exit(st, exited, "exited")
			},
			func() (
				[]ledger.Row,
				error,
			) {
				return ledger.Exit(st, exited, "exited")
			},
		},
		{
			"leave",
			func() (
				[]ledger.Row,
				error,
			) {
				return runner.Leave(st, "r1", func(string) bool { return false })
			},
			func() (
				[]ledger.Row,
				error,
			) {
				return ledger.Leave(st, "r1", func(string) bool { return false })
			},
		},
		{
			"lose",
			func() (
				[]ledger.Row,
				error,
			) {
				return runner.Lose(st, "claude", "s-1", "refused", "r1")
			},
			func() (
				[]ledger.Row,
				error,
			) {
				return ledger.Lose(st, "claude", "s-1", "refused", "r1")
			},
		},
		{
			"move away",
			func() (
				[]ledger.Row,
				error,
			) {
				return runner.MoveAway(st, "claude", "s-1", "t2", "r1")
			},
			func() (
				[]ledger.Row,
				error,
			) {
				return ledger.MoveAway(st, "claude", "s-1", "t2", "r1")
			},
		},
		{
			"stop",
			func() (
				[]ledger.Row,
				error,
			) {
				return runner.Stop(st, "diff", "interrupted")
			},
			func() (
				[]ledger.Row,
				error,
			) {
				return ledger.Stop(st, "diff", "interrupted")
			},
		},
		{
			"stopping",
			func() (
				[]ledger.Row,
				error,
			) {
				return runner.Stopping(st)
			},
			func() (
				[]ledger.Row,
				error,
			) {
				return ledger.Stopping(st)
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
