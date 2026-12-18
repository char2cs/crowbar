package branchout

import (
	branchoutthread "github.com/char2cs/crowbar/extensions/git/internal/branchout/thread"
)

type threadView struct {
	threads Threads
}

func (v threadView) Get(id string) (
	thread branchoutthread.Thread,
	err error,
) {
	host, err := v.threads.Get(id)
	if err != nil {
		return branchoutthread.Thread{}, err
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
	return v.threads.Move(thread, folder, &prepare, &values)
}
