package displace_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/capabilityfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/haltfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/resumefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/swapfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swap"
)

type switchDisplaceCase struct {
	name      string
	runners   []model.Runner
	Rows      []ledger.Row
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
	live := resumefix.LiveWith(t, c.runners)
	store := haltfix.StoreWith(t, c.Rows)
	ender := &swapfix.FakeSwitchEnder{Live: live, QuitErr: c.QuitErr}
	displace := swap.NewSwitchDisplace(live, swap.NewSwitchOrphans(store, live), ender)
	hold, park := swapfix.NewHold(t)
	retry, err := displace.Displace(park, hold, "t1")
	capabilityfix.RequireFailure(t, err, c.wantErr)
	require.Equal(t, c.wantRetry, retry)
	require.Equal(t, c.wantMark, ender.Marked)
	require.Equal(t, c.wantQuit, ender.Quit)
}

func TestSwitchDisplaceDisplace(t *testing.T) {
	runner := []model.Runner{{ID: "r1", CurrentChatID: "t1"}}
	tests := []switchDisplaceCase{
		{name: "nothing running"},
		{name: "idle runner is displaced", runners: runner, wantRetry: true, wantMark: []string{"t1"}, wantQuit: []string{"t1"}},
		{name: "a pending prompt sends the caller around again", runners: runner, Rows: pendingPromptRows(t, "r1"), wantRetry: true},
		{name: "a working turn refuses the switch", runners: runner, Rows: haltfix.RunningTurnRows(t, "r1"), wantErr: record.ErrBusy.Error()},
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
