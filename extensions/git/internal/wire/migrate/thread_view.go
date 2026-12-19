package migrate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate/thread"
)

type threadView struct {
	threads Threads
}

func (v threadView) Get(id string) (
	threadValue thread.Thread,
	found bool,
	err error,
) {
	host, err := v.threads.Get(id)
	if err != nil {
		return thread.Thread{}, false, missing(err)
	}
	threadValue = thread.Thread{SpaceID: host.SpaceID}
	if host.LastTurn != nil {
		threadValue.LastTurn = host.LastTurn.ID
	}
	if host.PendingMove != nil {
		threadValue.PendingMove = *host.PendingMove
	}
	return threadValue, true, nil
}

func (v threadView) Move(
	thread string,
	folder string,
	prepare string,
	values string,
) error {
	return v.threads.Move(thread, folder, &prepare, &values)
}

func missing(err error) error {
	if problem.AsError(err).Kind == problem.KindNotFound {
		return nil
	}
	return err
}
