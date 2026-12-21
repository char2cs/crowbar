package sessionmove_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/capabilityfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/preparefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/resumefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/sessionfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/sessionmove"
)

type sessionAnnounceCase struct {
	name      string
	owner     string
	ownerErr  error
	cleared   bool
	wantErr   string
	wantRelay string
}

func (c sessionAnnounceCase) announce(
	ctx context.Context,
	announce sessionmove.SessionAnnounce,
) (
	[]ledger.Row,
	error,
) {
	if c.cleared {
		return announce.AnnounceCleared(ctx, "t1", "claude", "s1")
	}
	return announce.Announce(ctx, "t1", "claude", "s1", "relay-new")
}

func (c sessionAnnounceCase) run(
	t *testing.T,
) {
	t.Helper()
	ctx := context.Background()
	store := preparefix.NewFakeLedger()
	if c.owner != "" && c.owner != "t1" {
		announceOn(t, store, c.owner, "relay-owner")
	}
	owners := fakeOwners{owner: c.owner, Err: c.ownerErr}
	giveUp := sessionmove.NewGiveUp(store, resumefix.LiveWith(t, []model.Runner(nil)), &sessionfix.FakeEnder{}, resumefix.FakeSnapshots{})
	announce := sessionmove.NewSessionAnnounce(store, owners, sessionmove.NewClaim(store, owners, giveUp))
	rows, err := c.announce(ctx, announce)
	capabilityfix.RequireFailure(t, err, c.wantErr)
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

func TestSessionAnnounce(t *testing.T) {
	tests := []sessionAnnounceCase{
		{name: "an unowned session is announced with the relay", wantRelay: "relay-new"},
		{name: "a session the thread already owns is announced in place", owner: "t1", wantRelay: "relay-new"},
		{name: "a session held by another thread is claimed with its relay", owner: "t2", wantRelay: "relay-owner"},
		{name: "a cleared session is announced", cleared: true},
		{name: "an owner lookup failure is reported", ownerErr: errors.New("down"), wantErr: "down"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
