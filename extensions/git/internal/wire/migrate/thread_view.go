package migrate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate"
)

type threadView struct {
	threads Threads
}

func (v threadView) Get(id string) (
	thread migrate.Thread,
	found bool,
	err error,
) {
	host, err := v.threads.Get(id)
	if err != nil {
		return migrate.Thread{}, false, missing(err)
	}
	thread = migrate.Thread{SpaceID: host.SpaceID}
	if host.LastTurn != nil {
		thread.LastTurn = host.LastTurn.ID
	}
	if host.PendingMove != nil {
		thread.PendingMove = *host.PendingMove
	}
	return thread, true, nil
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
	if guest.AsError(err).Kind == guest.KindNotFound {
		return nil
	}
	return err
}
