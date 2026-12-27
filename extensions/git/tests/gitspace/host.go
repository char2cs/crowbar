package gitspace

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/style"
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread/state"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	fakefolder "github.com/char2cs/crowbar/extensions/git/tests/fake/folder"
)

type folders struct {
	host *fake.Host
}

func (f folders) List(space string) (
	listed []spec.Folder,
	err error,
) {
	held, err := f.host.Folders.List(space)
	for _, entry := range held {
		listed = append(listed, folderOf(entry))
	}
	return listed, err
}

func (f folders) Move(
	space string,
	key string,
	parent string,
) error {
	found, ok := f.host.Folders.Find(space, key)
	if !ok {
		return fault.NewError(fault.KindNotFound, key)
	}
	found.Spec.Parent = &parent
	_, err := f.host.Folders.Upsert(found.Spec, &found.Rev)
	return err
}

func folderOf(entry fakefolder.Folder) spec.Folder {
	item := entry.Spec
	return spec.Folder{
		ID:  entry.ID,
		Rev: entry.Rev,
		Spec: spec.Spec{
			SpaceID: item.SpaceID,
			Key:     item.Key,
			Parent:  item.Parent,
			Path:    item.Path,
			Style:   style.Style{Label: item.Style.Label, Icon: item.Style.Icon},
			State:   spec.State{Phase: spec.Phase(item.State.Phase), Detail: item.State.Detail},
		},
	}
}

type threads struct {
	host *fake.Host
}

func (h threads) Get(id string) (
	found state.Thread,
	err error,
) {
	info, err := h.host.Threads.Get(id)
	return state.Thread{ID: info.ID, SpaceID: info.SpaceID, FolderID: info.FolderID}, err
}
