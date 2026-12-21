package sessionmove_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/preparefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/resumefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/sessionfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/sessionmove"
)

type giveUpCase struct {
	name      string
	announced bool
	runners   []model.Runner
	wantKinds int
	wantEnded []string
}

func (c giveUpCase) run(
	t *testing.T,
) {
	t.Helper()
	store := preparefix.NewFakeLedger()
	if c.announced {
		announceOn(t, store, "t2", "relay-owner")
	}
	ender := &sessionfix.FakeEnder{}
	giveUp := sessionmove.NewGiveUp(store, resumefix.LiveWith(t, c.runners), ender, resumefix.FakeSnapshots{})
	err := giveUp.GiveUp(context.Background(), "t2", "t1", "claude", "s1")
	require.NoError(t, err)
	require.Len(t, store.Kinds(), c.wantKinds)
	require.Equal(t, c.wantEnded, ender.Ended)
}

func TestSessionmoveGiveUpGiveUp(t *testing.T) {
	tests := []giveUpCase{
		{
			name: "the owner's agent on that provider is ended", announced: true, wantKinds: 2,
			runners:   []model.Runner{{ID: "r2", CurrentChatID: "t2", ProviderID: "claude"}},
			wantEnded: []string{"r2/moved"},
		},
		{
			name: "an agent on another provider keeps running", announced: true, wantKinds: 2,
			runners: []model.Runner{{ID: "r2", CurrentChatID: "t2", ProviderID: "codex"}},
		},
		{name: "an owner without agent just gives the session up", announced: true, wantKinds: 2},
		{name: "a thread that holds nothing writes nothing"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
