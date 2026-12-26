package thread

import (
	domainthread "github.com/char2cs/crowbar/extensions/git/internal/branchout/thread"
)

type threadView struct {
	Threads Source
}

func (v threadView) Get(id string) (
	thread domainthread.Thread,
	err error,
) {
	host, err := v.Threads.Get(id)
	if err != nil {
		return domainthread.Thread{}, err
	}
	if host.LastTurn != nil {
		thread.LastTurn = host.LastTurn.ID
	}
	if host.PendingMove != nil {
		thread.PendingMove = *host.PendingMove
	}
	if host.MoveFailed != nil {
		thread.MoveFailed = *host.MoveFailed
	}
	return thread, nil
}

func (v threadView) Move(
	thread string,
	folder string,
	prepare string,
	values string,
) error {
	return v.Threads.Move(thread, folder, &prepare, &values)
}

func New(
	threads Source,
) domainthread.Store {
	return threadView{
		Threads: threads,
	}
}
