package rig

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
)

type hostFolders struct {
	host *fake.Host
}

func (h hostFolders) List(space string) (
	folders []hostfolder.Folder,
	err error,
) {
	listed, err := h.host.Folders.List(space)
	for _, entry := range listed {
		folders = append(folders, hostFolderOf(entry))
	}
	return folders, err
}

func (h hostFolders) Move(
	space string,
	key string,
	parent string,
) error {
	found, ok := h.host.Folders.Find(space, key)
	if !ok {
		return fake.NewError(fake.KindNotFound, key)
	}
	found.Spec.Parent = &parent
	_, err := h.host.Folders.Upsert(found.Spec, &found.Rev)
	return err
}

func hostFolderOf(entry fake.Folder) hostfolder.Folder {
	spec := entry.Spec
	return hostfolder.Folder{
		ID:  entry.ID,
		Rev: entry.Rev,
		Spec: hostfolder.Spec{
			SpaceID: spec.SpaceID,
			Key:     spec.Key,
			Parent:  spec.Parent,
			Path:    spec.Path,
			Style:   hostfolder.Style{Label: spec.Style.Label, Icon: spec.Style.Icon},
			State:   hostfolder.State{Phase: hostfolder.Phase(spec.State.Phase), Detail: spec.State.Detail},
		},
	}
}
