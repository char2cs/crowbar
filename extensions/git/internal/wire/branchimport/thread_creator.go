package branchimport

import (
	hostthread "github.com/char2cs/crowbar/extensions/git/internal/host/thread"
)

type threadCreator struct {
	threads Threads
}

func (t threadCreator) Create(
	space string,
	folder string,
) (
	id string,
	err error,
) {
	return t.threads.Create(hostthread.Spec{SpaceID: space, Folder: folder})
}
