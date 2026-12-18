package rig

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	hostthread "github.com/char2cs/crowbar/extensions/git/internal/host/thread"
)

type hostThreads struct {
	host *fake.Host
}

func (h hostThreads) Get(id string) (
	found hostthread.Thread,
	err error,
) {
	info, err := h.host.Threads.Get(id)
	if err != nil {
		return hostthread.Thread{}, err
	}
	found = hostthread.Thread{ID: info.ID, SpaceID: info.SpaceID, PendingMove: info.PendingMove, MoveFailed: info.MoveFailed}
	if info.LastTurn != nil {
		found.LastTurn = &hostthread.Turn{ID: info.LastTurn.ID}
	}
	return found, nil
}

func (h hostThreads) Move(
	id string,
	folder string,
	prepare *string,
	prepareValues *string,
) error {
	return h.host.Threads.Move(id, folder, prepare, prepareValues)
}
