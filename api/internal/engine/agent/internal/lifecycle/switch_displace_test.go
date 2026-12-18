package lifecycle_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type fakeSwitchEnder struct {
	live    *lifecycle.RunnerLive
	marked  []string
	quit    []string
	quitErr error
}

func (e *fakeSwitchEnder) MarkOutgoingEnding(
	threadID string,
) {
	e.marked = append(e.marked, threadID)
}

func (e *fakeSwitchEnder) QuitOutgoingCLI(
	_ context.Context,
	threadID string,
) error {
	e.quit = append(e.quit, threadID)
	if e.quitErr == nil && e.live != nil {
		e.live.Remove("r1")
	}
	return e.quitErr
}

type switchDisplaceCase struct {
	name      string
	runners   []session.Runner
	rows      []transcript.AliasLedgerRow
	quitErr   error
	wantRetry bool
	wantErr   string
	wantMark  []string
	wantQuit  []string
}

func (c switchDisplaceCase) run(
	t *testing.T,
) {
	t.Helper()
	live := liveWith(t, c.runners)
	store := storeWith(t, c.rows)
	ender := &fakeSwitchEnder{live: live, quitErr: c.quitErr}
	displace := lifecycle.NewSwitchDisplace(live, lifecycle.NewSwitchOrphans(store, live), ender)
	hold, park := newHold(t)
	retry, err := displace.Displace(park, hold, "t1")
	requireFailure(t, err, c.wantErr)
	require.Equal(t, c.wantRetry, retry)
	require.Equal(t, c.wantMark, ender.marked)
	require.Equal(t, c.wantQuit, ender.quit)
}

func TestSwitchDisplaceDisplace(t *testing.T) {
	runner := []session.Runner{{ID: "r1", CurrentChatID: "t1"}}
	tests := []switchDisplaceCase{
		{name: "nothing running"},
		{name: "idle runner is displaced", runners: runner, wantRetry: true, wantMark: []string{"t1"}, wantQuit: []string{"t1"}},
		{name: "a pending prompt sends the caller around again", runners: runner, rows: pendingPromptRows(t, "r1"), wantRetry: true},
		{name: "a working turn refuses the switch", runners: runner, rows: runningTurnRows(t, "r1"), wantErr: fault.ErrBusy.Error()},
		{
			name: "the old CLI will not quit", runners: runner, quitErr: errors.New("stuck"),
			wantErr: "stuck", wantMark: []string{"t1"}, wantQuit: []string{"t1"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.run(t)
		})
	}
}
