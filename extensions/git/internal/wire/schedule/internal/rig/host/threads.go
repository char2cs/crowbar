package host

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread"
)

type Threads struct {
	Host *fake.Host
}

func (h Threads) List(folder string) (
	listed []thread.Thread,
	err error,
) {
	infos, err := h.Host.Threads.List(folder)
	for _, info := range infos {
		listed = append(listed, thread.Thread{ID: info.ID, SpaceID: info.SpaceID, FolderID: info.FolderID})
	}
	return listed, err
}

func (h Threads) Get(id string) (
	found thread.Thread,
	err error,
) {
	info, err := h.Host.Threads.Get(id)
	return thread.Thread{ID: info.ID, SpaceID: info.SpaceID, FolderID: info.FolderID}, err
}
