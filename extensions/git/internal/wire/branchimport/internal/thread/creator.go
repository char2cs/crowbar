package thread

import (
	state "github.com/char2cs/crowbar/extensions/git/internal/host/thread/state"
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
	return t.Threads.Create(state.Spec{SpaceID: space, Folder: folder})
}
