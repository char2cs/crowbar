package testkit

import (
	"context"
	"sync"

	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/peer"
)

type RelayFarm struct {
	mu      sync.Mutex
	Spawned []peer.Server
	Peers   []*FakeRelay
	Failing []string
}

func (f *RelayFarm) Spawn(
	_ context.Context,
	server peer.Server,
) (
	peer.Peer,
	error,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	relay := NewFakeRelay([]string{"get_review_scope", "set_chat_title"}, f.Failing)
	f.Spawned = append(f.Spawned, server)
	f.Peers = append(f.Peers, relay)
	return relay, nil
}

func (f *RelayFarm) Count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.Spawned)
}
