package thread

import (
	domainthread "github.com/char2cs/crowbar/extensions/git/internal/host/thread"
)

type creator struct {
	Threads Source
}

func (t creator) Create(
	space string,
	folder string,
) (
	id string,
	err error,
) {
	return t.Threads.Create(domainthread.Spec{SpaceID: space, Folder: folder})
}
