package host

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread"
)

type Threads struct {
	Host *fake.Host
}

func (h Threads) Get(id string) (
	found thread.Thread,
	err error,
) {
	info, err := h.Host.Threads.Get(id)
	if err != nil {
		return thread.Thread{}, err
	}
	found = thread.Thread{ID: info.ID, SpaceID: info.SpaceID, PendingMove: info.PendingMove, MoveFailed: info.MoveFailed}
	if info.LastTurn != nil {
		found.LastTurn = &thread.Turn{ID: info.LastTurn.ID}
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
