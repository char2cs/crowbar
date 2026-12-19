package thread

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread/state"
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
	return t.Threads.Create(state.Spec{SpaceID: space, Folder: folder})
}
