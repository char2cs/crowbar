package swaplaunch_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/capabilityfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swapdep"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swaplaunch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type fakeConversations struct {
	turns    []model.LedgerTurn
	turnsErr error
	Err      error
	whole    int
	since    []time.Time
}

func (c *fakeConversations) Whole(
	_ context.Context,
	_ string,
) (
	string,
	error,
) {
	c.whole++
	return "handoff", c.Err
}

func (c *fakeConversations) Since(
	_ context.Context,
	_ string,
	leftAt time.Time,
) (
	string,
	error,
) {
	c.since = append(c.since, leftAt)
	return "handoff", c.Err
}

func (c *fakeConversations) Turns(
	_ context.Context,
	_ string,
) (
	[]model.LedgerTurn,
	error,
) {
	return c.turns, c.turnsErr
}

type switchHandoffCase struct {
	name      string
	sessionID string
	conv      *fakeConversations
	want      swapdep.SwitchHandover
	wantWhole int
	wantSince []time.Time
	wantErr   string
}

func (c switchHandoffCase) run(
	t *testing.T,
) {
	t.Helper()
	got, err := swaplaunch.NewSwitchHandoff(c.conv).Of(context.Background(), "t1", "codex", c.sessionID)
	capabilityfix.RequireFailure(t, err, c.wantErr)
	if c.wantErr != "" {
		return
	}
	require.Equal(t, c.want, got)
	require.Equal(t, c.wantWhole, c.conv.whole)
	require.Equal(t, c.wantSince, c.conv.since)
}

func TestSwitchHandoffOf(t *testing.T) {
	left := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	turns := []model.LedgerTurn{
		{Provider: "codex", SessionID: "s1", At: left.Add(-time.Hour)},
		{Provider: "codex", SessionID: "s1", At: left},
		{Provider: "claude", SessionID: "c1", At: left.Add(time.Hour)},
		{Provider: "claude", SessionID: "c1", At: left.Add(2 * time.Hour)},
	}
	tests := []switchHandoffCase{
		{
			name: "fresh session carries the whole conversation", conv: &fakeConversations{turns: turns},
			want: swapdep.SwitchHandover{Conversation: "handoff"}, wantWhole: 1,
		},
		{
			name: "resumed session carries only what it missed", sessionID: "s1", conv: &fakeConversations{turns: turns},
			want:      swapdep.SwitchHandover{Conversation: "handoff", GapTurns: 2, Resuming: true},
			wantSince: []time.Time{left},
		},
		{name: "turns unreadable", sessionID: "s1", conv: &fakeConversations{turnsErr: errors.New("db")}, wantErr: "last turn on the session"},
		{name: "assembly of a fresh handoff fails", conv: &fakeConversations{Err: errors.New("db")}, wantErr: "assemble handoff"},
		{name: "assembly of a resumed handoff fails", sessionID: "s1", conv: &fakeConversations{Err: errors.New("db")}, wantErr: "assemble handoff"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.run(t)
		})
	}
}
