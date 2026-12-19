package thread

import (
	domainthread "github.com/char2cs/crowbar/extensions/git/internal/host/thread"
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
	return t.Threads.Create(domainthread.Spec{SpaceID: space, Folder: folder})
}
