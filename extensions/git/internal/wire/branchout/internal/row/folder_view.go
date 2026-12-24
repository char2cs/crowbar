package row

import (
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/port"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/record"
	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	style "github.com/char2cs/crowbar/extensions/git/internal/host/folder/style"
)

type folderView struct {
	Folders Folders
}

func (v folderView) List(space string) (
	specs []record.Spec,
	err error,
) {
	listed, err := v.Folders.List(space)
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
	item record.Spec,
) error {
	_, err := v.Folders.Upsert(hostSpecOf(space, item), nil)
	return err
}

func (v folderView) Relabel(
	space string,
	key string,
	label string,
) error {
	return v.Folders.Relabel(space, key, label)
}

func (v folderView) Remove(
	space string,
	key string,
) error {
	return v.Folders.Remove(space, key)
}

func specOf(item spec.Spec) record.Spec {
	return record.Spec{
		Key:    item.Key,
		Parent: item.Parent,
		Path:   item.Path,
		Style: record.Style{
			Icon:      item.Style.Icon,
			Font:      record.Font(item.Style.Font),
			Label:     item.Style.Label,
			Subtext:   item.Style.Subtext,
			TitleFrom: record.TitleFrom(item.Style.TitleFrom),
			View:      item.Style.View,
		},
		State:     record.State{Phase: record.Phase(item.State.Phase), Detail: item.State.Detail},
		ForThread: item.ForThread,
	}
}

func hostSpecOf(
	space string,
	item record.Spec,
) spec.Spec {
	return spec.Spec{
		SpaceID: space,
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
	}
}

func New(
	folders Folders,
) port.Folders {
	return folderView{
		Folders: folders,
	}
}
