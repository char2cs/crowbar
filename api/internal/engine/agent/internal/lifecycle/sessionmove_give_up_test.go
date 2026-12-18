package lifecycle_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

type giveUpCase struct {
	name      string
	announced bool
	runners   []session.Runner
	wantKinds int
	wantEnded []string
}

func (c giveUpCase) run(
	t *testing.T,
) {
	t.Helper()
	store := newFakeLedger()
	if c.announced {
		announceOn(t, store, "t2", "relay-owner")
	}
	ender := &fakeEnder{}
	giveUp := lifecycle.NewSessionmoveGiveUp(store, liveWith(t, c.runners), ender, fakeSnapshots{})
	err := giveUp.GiveUp(context.Background(), "t2", "t1", "claude", "s1")
	require.NoError(t, err)
	require.Len(t, store.kinds(), c.wantKinds)
	require.Equal(t, c.wantEnded, ender.ended)
}

func TestSessionmoveGiveUpGiveUp(t *testing.T) {
	tests := []giveUpCase{
		{
			name: "the owner's agent on that provider is ended", announced: true, wantKinds: 2,
			runners:   []session.Runner{{ID: "r2", CurrentChatID: "t2", ProviderID: "claude"}},
			wantEnded: []string{"r2/moved"},
		},
		{
			name: "an agent on another provider keeps running", announced: true, wantKinds: 2,
			runners: []session.Runner{{ID: "r2", CurrentChatID: "t2", ProviderID: "codex"}},
		},
		{name: "an owner without agent just gives the session up", announced: true, wantKinds: 2},
		{name: "a thread that holds nothing writes nothing"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
