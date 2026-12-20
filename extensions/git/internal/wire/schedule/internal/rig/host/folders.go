package host

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	style "github.com/char2cs/crowbar/extensions/git/internal/host/folder/style"
)

type Folders struct {
	Host *fake.Host
}

func (h Folders) List(space string) (
	folders []spec.Folder,
	err error,
) {
	listed, err := h.Host.Folders.List(space)
	for _, entry := range listed {
		folders = append(folders, hostFolderOf(entry))
	}
	return folders, err
}

func (h Folders) Move(
	space string,
	key string,
	parent string,
) error {
	found, ok := h.Host.Folders.Find(space, key)
	if !ok {
		return fault.NewError(fault.KindNotFound, key)
	}
	found.Spec.Parent = &parent
	_, err := h.Host.Folders.Upsert(found.Spec, &found.Rev)
	return err
}

func hostFolderOf(entry folder.Folder) spec.Folder {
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
