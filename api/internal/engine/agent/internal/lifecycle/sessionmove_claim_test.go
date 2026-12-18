package lifecycle_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

type fakeOwners struct {
	owner string
	err   error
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
	return o.owner, o.owner != "", o.err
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
	ledger.RunnerStarted,
	bool,
	error,
) {
	return "", ledger.RunnerStarted{}, false, nil
}

func announceOn(
	t *testing.T,
	store *fakeLedger,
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
		return ledger.Announce(st, "claude", "s1", "", relayID, nil)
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
	store := newFakeLedger()
	if c.owner != "" {
		announceOn(t, store, c.owner, "relay-owner")
	}
	var runners []session.Runner
	if c.ownerLive {
		runners = []session.Runner{{ID: "r2", CurrentChatID: "t2", ProviderID: "claude"}}
	}
	ender := &fakeEnder{}
	giveUp := lifecycle.NewSessionmoveGiveUp(store, liveWith(t, runners), ender, fakeSnapshots{})
	move := lifecycle.NewSessionmoveClaim(store, fakeOwners{owner: c.owner, err: c.ownerErr}, giveUp)
	rows, err := move.Claim(ctx, "t1", "claude", "s1", "relay-new")
	requireFailure(t, err, c.wantErr)
	require.Equal(t, c.wantEnded, ender.ended)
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
