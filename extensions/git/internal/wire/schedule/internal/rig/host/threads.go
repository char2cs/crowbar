package host

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	hostthread "github.com/char2cs/crowbar/extensions/git/internal/host/thread"
)

type Threads struct {
	Host *fake.Host
}

func (h Threads) List(folder string) (
	listed []hostthread.Thread,
	err error,
) {
	infos, err := h.Host.Threads.List(folder)
	for _, info := range infos {
		listed = append(listed, hostthread.Thread{ID: info.ID, SpaceID: info.SpaceID, FolderID: info.FolderID})
	}
	return listed, err
}

func (h Threads) Get(id string) (
	found hostthread.Thread,
	err error,
) {
	info, err := h.Host.Threads.Get(id)
	return hostthread.Thread{ID: info.ID, SpaceID: info.SpaceID, FolderID: info.FolderID}, err
}
