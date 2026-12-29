package displace_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swap/displace"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swap/orphan"
)

type switchDisplaceCase struct {
	name      string
	runners   []model.Runner
	Rows      []ledger.Row
	owes      bool
	QuitErr   error
	wantRetry bool
	wantErr   string
	wantMark  []string
	wantQuit  []string
}

func (c switchDisplaceCase) run(
	t *testing.T,
) {
	t.Helper()
	live := displace.LiveWith(t, c.runners)
	store := displace.StoreWith(t, c.Rows)
	ender := &displace.FakeSwitchEnder{Live: live, QuitErr: c.QuitErr}
	switcher := displace.NewDisplace(live, orphan.NewOrphan(store, live).Settle, c.owing, ender)
	hold, park := displace.NewHold(t)
	retry, err := switcher.Displace(park, hold, "t1")
	displace.RequireFailure(t, err, c.wantErr)
	require.Equal(t, c.wantRetry, retry)
	require.Equal(t, c.wantMark, ender.Marked)
	require.Equal(t, c.wantQuit, ender.Quit)
}

func (c switchDisplaceCase) owing(
	context.Context,
	string,
	ledger.State,
) bool {
	return c.owes
}

func TestSwitchDisplaceDisplace(t *testing.T) {
	runner := []model.Runner{{ID: "r1", CurrentChatID: "t1"}}
	tests := []switchDisplaceCase{
		{name: "nothing running"},
		{name: "idle runner is displaced", runners: runner, wantRetry: true, wantMark: []string{"t1"}, wantQuit: []string{"t1"}},
		{name: "a pending prompt sends the caller around again", runners: runner, Rows: displace.PendingPromptRows(t, "r1"), wantRetry: true},
		{name: "a working turn refuses the switch", runners: runner, Rows: displace.RunningTurnRows(t, "r1"), wantErr: record.ErrBusy.Error()},
		{name: "a CLI still at work on what it was handed refuses the switch", runners: runner, owes: true, wantErr: record.ErrBusy.Error()},
		{
			name: "the old CLI will not quit", runners: runner, QuitErr: errors.New("stuck"),
			wantErr: "stuck", wantMark: []string{"t1"}, wantQuit: []string{"t1"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.run(t)
		})
	}
}
