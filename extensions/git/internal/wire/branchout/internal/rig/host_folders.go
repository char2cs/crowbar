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
		folders = append(folders, HostFolderOf(entry))
	}
	return folders, err
}

func (h hostFolders) Upsert(
	spec hostfolder.Spec,
	expectedRev *uint64,
) (
	stored hostfolder.Folder,
	err error,
) {
	upserted, err := h.host.Folders.Upsert(FakeSpecOf(spec), expectedRev)
	return HostFolderOf(upserted), err
}

func (h hostFolders) Remove(
	space string,
	key string,
) error {
	return h.host.Folders.Remove(space, key)
}

func (h hostFolders) AllocatePath(
	space string,
	hint string,
) (
	path string,
	err error,
) {
	return h.host.Folders.AllocatePath(space, hint)
}

func HostFolderOf(entry fake.Folder) hostfolder.Folder {
	spec := entry.Spec
	return hostfolder.Folder{
		ID:  entry.ID,
		Rev: entry.Rev,
		Spec: hostfolder.Spec{
			SpaceID: spec.SpaceID,
			Key:     spec.Key,
			Parent:  spec.Parent,
			Path:    spec.Path,
			Style: hostfolder.Style{
				Icon:      spec.Style.Icon,
				Font:      hostfolder.Font(spec.Style.Font),
				Label:     spec.Style.Label,
				Subtext:   spec.Style.Subtext,
				TitleFrom: hostfolder.TitleFrom(spec.Style.TitleFrom),
				View:      spec.Style.View,
			},
			State:     hostfolder.State{Phase: hostfolder.Phase(spec.State.Phase), Detail: spec.State.Detail},
			ForThread: spec.ForThread,
		},
	}
}

func FakeSpecOf(spec hostfolder.Spec) fake.FolderSpec {
	return fake.FolderSpec{
		SpaceID: spec.SpaceID,
		Key:     spec.Key,
		Parent:  spec.Parent,
		Path:    spec.Path,
		Style: fake.Style{
			Icon:      spec.Style.Icon,
			Font:      string(spec.Style.Font),
			Label:     spec.Style.Label,
			Subtext:   spec.Style.Subtext,
			TitleFrom: string(spec.Style.TitleFrom),
			View:      spec.Style.View,
		},
		State:     fake.FolderState{Phase: string(spec.State.Phase), Detail: spec.State.Detail},
		ForThread: spec.ForThread,
	}
}
