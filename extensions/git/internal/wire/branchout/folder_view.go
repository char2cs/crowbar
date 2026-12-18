package branchout

import (
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/record"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
)

type folderView struct {
	folders Folders
}

func (v folderView) List(space string) (
	specs []record.Spec,
	err error,
) {
	listed, err := v.folders.List(space)
	if err != nil {
		return nil, err
	}
	specs = make([]record.Spec, 0, len(listed))
	for _, entry := range listed {
		specs = append(specs, specOf(entry.Spec))
	}
	return specs, nil
}

func (v folderView) Upsert(
	space string,
	spec record.Spec,
) error {
	_, err := v.folders.Upsert(hostSpecOf(space, spec), nil)
	return err
}

func (v folderView) Remove(
	space string,
	key string,
) error {
	return v.folders.Remove(space, key)
}

func specOf(spec hostfolder.Spec) record.Spec {
	return record.Spec{
		Key:    spec.Key,
		Parent: spec.Parent,
		Path:   spec.Path,
		Style: record.Style{
			Icon:      spec.Style.Icon,
			Font:      record.Font(spec.Style.Font),
			Label:     spec.Style.Label,
			Subtext:   spec.Style.Subtext,
			TitleFrom: record.TitleFrom(spec.Style.TitleFrom),
			View:      spec.Style.View,
		},
		State:     record.State{Phase: record.Phase(spec.State.Phase), Detail: spec.State.Detail},
		ForThread: spec.ForThread,
	}
}

func hostSpecOf(
	space string,
	spec record.Spec,
) hostfolder.Spec {
	return hostfolder.Spec{
		SpaceID: space,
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
	}
}
