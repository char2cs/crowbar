package rig

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	hostthread "github.com/char2cs/crowbar/extensions/git/internal/host/thread"
)

type hostThreads struct {
	host *fake.Host
}

func (h hostThreads) List(folder string) (
	listed []hostthread.Thread,
	err error,
) {
	infos, err := h.host.Threads.List(folder)
	for _, info := range infos {
		listed = append(listed, hostthread.Thread{ID: info.ID, SpaceID: info.SpaceID, FolderID: info.FolderID})
	}
	return listed, err
}

func (h hostThreads) Get(id string) (
	found hostthread.Thread,
	err error,
) {
	info, err := h.host.Threads.Get(id)
	return hostthread.Thread{ID: info.ID, SpaceID: info.SpaceID, FolderID: info.FolderID}, err
}
