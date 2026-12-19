package host

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	domainspec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/style"
)

type Folders struct {
	Host *fake.Host
}

func (h Folders) List(space string) (
	folders []domainspec.Folder,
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

func hostFolderOf(entry folder.Folder) domainspec.Folder {
	spec := entry.Spec
	return domainspec.Folder{
		ID:  entry.ID,
		Rev: entry.Rev,
		Spec: domainspec.Spec{
			SpaceID: spec.SpaceID,
			Key:     spec.Key,
			Parent:  spec.Parent,
			Path:    spec.Path,
			Style:   style.Style{Label: spec.Style.Label, Icon: spec.Style.Icon},
			State:   domainspec.State{Phase: domainspec.Phase(spec.State.Phase), Detail: spec.State.Detail},
		},
	}
}
