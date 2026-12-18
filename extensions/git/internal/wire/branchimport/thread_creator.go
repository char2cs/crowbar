package branchimport

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread/state"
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
	return t.threads.Create(state.Spec{SpaceID: space, Folder: folder})
}
