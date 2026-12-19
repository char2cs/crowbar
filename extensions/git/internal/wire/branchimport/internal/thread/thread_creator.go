package thread

import (
	hostthread "github.com/char2cs/crowbar/extensions/git/internal/host/thread"
)

type ThreadCreator struct {
	Threads Threads
}

func (t ThreadCreator) Create(
	space string,
	folder string,
) (
	id string,
	err error,
) {
	return t.Threads.Create(hostthread.Spec{SpaceID: space, Folder: folder})
}
