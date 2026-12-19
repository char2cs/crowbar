package row

import (
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/record"
	domainspec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/style"
)

type FolderView struct {
	Folders Folders
}

func (v FolderView) List(space string) (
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

func (v FolderView) Upsert(
	space string,
	spec record.Spec,
) error {
	_, err := v.Folders.Upsert(hostSpecOf(space, spec), nil)
	return err
}

func (v FolderView) Remove(
	space string,
	key string,
) error {
	return v.Folders.Remove(space, key)
}

func specOf(spec domainspec.Spec) record.Spec {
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
) domainspec.Spec {
	return domainspec.Spec{
		SpaceID: space,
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
	}
}
