package host

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	hostthread "github.com/char2cs/crowbar/extensions/git/internal/host/thread"
)

type Threads struct {
	Host *fake.Host
}

func (h Threads) Get(id string) (
	found hostthread.Thread,
	err error,
) {
	info, err := h.Host.Threads.Get(id)
	if err != nil {
		return hostthread.Thread{}, err
	}
	found = hostthread.Thread{ID: info.ID, SpaceID: info.SpaceID, PendingMove: info.PendingMove, MoveFailed: info.MoveFailed}
	if info.LastTurn != nil {
		found.LastTurn = &hostthread.Turn{ID: info.LastTurn.ID}
	}
	return found, nil
}

func (h Threads) Move(
	id string,
	folder string,
	prepare *string,
	prepareValues *string,
) error {
	return h.Host.Threads.Move(id, folder, prepare, prepareValues)
}
