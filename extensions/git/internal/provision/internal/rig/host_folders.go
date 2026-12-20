package rig

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	domainfolder "github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/style"
)

type hostFolders struct {
	Host   *fake.Host
	Pinned map[string]string
}

func (f *hostFolders) AllocatePath(
	space string,
	hint string,
) (
	path string,
	err error,
) {
	if pinned, found := f.Pinned[hint]; found {
		return pinned, nil
	}
	path, err = f.Host.Folders.AllocatePath(space, hint)
	f.Pinned[hint] = path
	return path, err
}

func (f *hostFolders) Upsert(
	space string,
	spec spec.Spec,
) error {
	_, err := f.Host.Folders.Upsert(toFake(space, spec), nil)
	return err
}

func (f *hostFolders) List(space string) (
	specs []spec.Spec,
	err error,
) {
	listed, err := f.Host.Folders.List(space)
	for _, folder := range listed {
		specs = append(specs, fromFake(folder.Spec))
	}
	return specs, err
}

func toFake(
	space string,
	spec spec.Spec,
) domainfolder.Spec {
	return domainfolder.Spec{
		SpaceID: space,
		Key:     spec.Key,
		Parent:  spec.Parent,
		Path:    spec.Path,
		Style: domainfolder.Style{
			Icon:      spec.Style.Icon,
			Font:      string(spec.Style.Font),
			Label:     spec.Style.Label,
			Subtext:   spec.Style.Subtext,
			TitleFrom: string(spec.Style.TitleFrom),
			View:      spec.Style.View,
		},
		State:     domainfolder.State{Phase: string(spec.State.Phase), Detail: spec.State.Detail},
		ForThread: spec.ForThread,
	}
}

func fromFake(specValue domainfolder.Spec) spec.Spec {
	return spec.Spec{
		Key:    specValue.Key,
		Parent: specValue.Parent,
		Path:   specValue.Path,
		Style: style.Style{
			Icon:      specValue.Style.Icon,
			Font:      style.Font(specValue.Style.Font),
			Label:     specValue.Style.Label,
			Subtext:   specValue.Style.Subtext,
			TitleFrom: style.TitleFrom(specValue.Style.TitleFrom),
			View:      specValue.Style.View,
		},
		State:     spec.State{Phase: spec.Phase(specValue.State.Phase), Detail: specValue.State.Detail},
		ForThread: specValue.ForThread,
	}
}
