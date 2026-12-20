package sessionmove_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/capabilityfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/preparefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/resumefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/sessionfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/sessionmove"
)

type fakeOwners struct {
	owner string
	Err   error
}

func (o fakeOwners) SessionOwner(
	_ context.Context,
	_ string,
	_ string,
) (
	string,
	bool,
	error,
) {
	return o.owner, o.owner != "", o.Err
}

func (o fakeOwners) RelayOwner(
	_ context.Context,
	_ string,
) (
	string,
	bool,
	error,
) {
	return "", false, nil
}

func (o fakeOwners) RunnerStart(
	_ context.Context,
	_ string,
) (
	string,
	runner.RunnerStarted,
	bool,
	error,
) {
	return "", runner.RunnerStarted{}, false, nil
}

func announceOn(
	t *testing.T,
	store *preparefix.FakeLedger,
	threadID string,
	relayID string,
) {
	t.Helper()
	_, _, err := store.Do(context.Background(), threadID, func(
		st ledger.State,
	) (
		[]ledger.Row,
		error,
	) {
		return runner.Announce(st, "claude", "s1", "", relayID, nil)
	})
	require.NoError(t, err)
}

type sessionMoveCase struct {
	name      string
	owner     string
	ownerErr  error
	ownerLive bool
	wantEnded []string
	wantErr   string
	wantRelay string
}

func (c sessionMoveCase) run(
	t *testing.T,
) {
	t.Helper()
	ctx := context.Background()
	store := preparefix.NewFakeLedger()
	if c.owner != "" {
		announceOn(t, store, c.owner, "relay-owner")
	}
	var runners []model.Runner
	if c.ownerLive {
		runners = []model.Runner{{ID: "r2", CurrentChatID: "t2", ProviderID: "claude"}}
	}
	ender := &sessionfix.FakeEnder{}
	giveUp := sessionmove.NewGiveUp(store, resumefix.LiveWith(t, runners), ender, resumefix.FakeSnapshots{})
	move := sessionmove.NewClaim(store, fakeOwners{owner: c.owner, Err: c.ownerErr}, giveUp)
	rows, err := move.Claim(ctx, "t1", "claude", "s1", "relay-new")
	capabilityfix.RequireFailure(t, err, c.wantErr)
	require.Equal(t, c.wantEnded, ender.Ended)
	if c.wantErr != "" {
		return
	}
	require.NotEmpty(t, rows)
	st, err := store.State(ctx, "t1")
	require.NoError(t, err)
	conversation, holds := st.Conversation("claude")
	require.True(t, holds)
	require.Equal(t, "s1", conversation.SessionID)
	require.Equal(t, c.wantRelay, conversation.RelayID)
}

func TestSessionMoveClaim(t *testing.T) {
	tests := []sessionMoveCase{
		{name: "an unowned session is announced on the thread", wantRelay: "relay-new"},
		{name: "an owned session moves to the thread with its relay", owner: "t2", wantRelay: "relay-owner"},
		{
			name: "the owner's live agent on that provider is ended", owner: "t2", ownerLive: true,
			wantRelay: "relay-owner", wantEnded: []string{"r2/moved"},
		},
		{name: "an owner lookup failure is reported", ownerErr: errors.New("down"), wantErr: "down"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.run(t)
		})
	}
}
