package branchout

import (
	"github.com/char2cs/crowbar/extensions/git/internal/branchout"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
)

type folderView struct {
	folders Folders
}

func (v folderView) List(space string) (
	specs []branchout.Spec,
	err error,
) {
	listed, err := v.folders.List(space)
	if err != nil {
		return nil, err
	}
	specs = make([]branchout.Spec, 0, len(listed))
	for _, entry := range listed {
		specs = append(specs, specOf(entry.Spec))
	}
	return specs, nil
}

func (v folderView) Upsert(
	space string,
	spec branchout.Spec,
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

func specOf(spec hostfolder.Spec) branchout.Spec {
	return branchout.Spec{
		Key:    spec.Key,
		Parent: spec.Parent,
		Path:   spec.Path,
		Style: branchout.Style{
			Icon:      spec.Style.Icon,
			Font:      branchout.Font(spec.Style.Font),
			Label:     spec.Style.Label,
			Subtext:   spec.Style.Subtext,
			TitleFrom: branchout.TitleFrom(spec.Style.TitleFrom),
			View:      spec.Style.View,
		},
		State:     branchout.State{Phase: branchout.Phase(spec.State.Phase), Detail: spec.State.Detail},
		ForThread: spec.ForThread,
	}
}

func hostSpecOf(
	space string,
	specValue branchout.Spec,
) hostfolder.Spec {
	return hostfolder.Spec{
		SpaceID: space,
		Key:     specValue.Key,
		Parent:  specValue.Parent,
		Path:    specValue.Path,
		Style: hostfolder.Style{
			Icon:      specValue.Style.Icon,
			Font:      hostfolder.Font(specValue.Style.Font),
			Label:     specValue.Style.Label,
			Subtext:   specValue.Style.Subtext,
			TitleFrom: hostfolder.TitleFrom(specValue.Style.TitleFrom),
			View:      specValue.Style.View,
		},
		State:     hostfolder.State{Phase: hostfolder.Phase(specValue.State.Phase), Detail: specValue.State.Detail},
		ForThread: specValue.ForThread,
	}
}
