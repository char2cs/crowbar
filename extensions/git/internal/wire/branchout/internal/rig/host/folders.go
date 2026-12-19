package host

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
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

func (h Folders) Upsert(
	spec domainspec.Spec,
	expectedRev *uint64,
) (
	stored domainspec.Folder,
	err error,
) {
	upserted, err := h.Host.Folders.Upsert(fakeSpecOf(spec), expectedRev)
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
			Style: style.Style{
				Icon:      spec.Style.Icon,
				Font:      style.Font(spec.Style.Font),
				Label:     spec.Style.Label,
				Subtext:   spec.Style.Subtext,
				TitleFrom: style.TitleFrom(spec.Style.TitleFrom),
				View:      spec.Style.View,
			},
			State:     domainspec.State{Phase: domainspec.Phase(spec.State.Phase), Detail: spec.State.Detail},
			ForThread: spec.ForThread,
		},
	}
}

func fakeSpecOf(spec domainspec.Spec) folder.FolderSpec {
	return folder.FolderSpec{
		SpaceID: spec.SpaceID,
		Key:     spec.Key,
		Parent:  spec.Parent,
		Path:    spec.Path,
		Style: folder.Style{
			Icon:      spec.Style.Icon,
			Font:      string(spec.Style.Font),
			Label:     spec.Style.Label,
			Subtext:   spec.Style.Subtext,
			TitleFrom: string(spec.Style.TitleFrom),
			View:      spec.Style.View,
		},
		State:     folder.FolderState{Phase: string(spec.State.Phase), Detail: spec.State.Detail},
		ForThread: spec.ForThread,
	}
}
