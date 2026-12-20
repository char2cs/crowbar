package host

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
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

func (h Folders) Upsert(
	item spec.Spec,
	expectedRev *uint64,
) (
	stored spec.Folder,
	err error,
) {
	upserted, err := h.Host.Folders.Upsert(fakeSpecOf(item), expectedRev)
	return hostFolderOf(upserted), err
}

func (h Folders) Remove(
	space string,
	key string,
) error {
	return h.Host.Folders.Remove(space, key)
}

func (h Folders) AllocatePath(
	space string,
	hint string,
) (
	path string,
	err error,
) {
	return h.Host.Folders.AllocatePath(space, hint)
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
			Style: style.Style{
				Icon:      item.Style.Icon,
				Font:      style.Font(item.Style.Font),
				Label:     item.Style.Label,
				Subtext:   item.Style.Subtext,
				TitleFrom: style.TitleFrom(item.Style.TitleFrom),
				View:      item.Style.View,
			},
			State:     spec.State{Phase: spec.Phase(item.State.Phase), Detail: item.State.Detail},
			ForThread: item.ForThread,
		},
	}
}

func fakeSpecOf(item spec.Spec) folder.Spec {
	return folder.Spec{
		SpaceID: item.SpaceID,
		Key:     item.Key,
		Parent:  item.Parent,
		Path:    item.Path,
		Style: folder.Style{
			Icon:      item.Style.Icon,
			Font:      string(item.Style.Font),
			Label:     item.Style.Label,
			Subtext:   item.Style.Subtext,
			TitleFrom: string(item.Style.TitleFrom),
			View:      item.Style.View,
		},
		State:     folder.State{Phase: string(item.State.Phase), Detail: item.State.Detail},
		ForThread: item.ForThread,
	}
}
