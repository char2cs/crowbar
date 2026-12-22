package provisionhost

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	domainfolder "github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/style"
)

type Folders struct {
	Host   *fake.Host
	Pinned map[string]string
}

func (f *Folders) AllocatePath(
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

func (f *Folders) Upsert(
	space string,
	folderSpec spec.Spec,
) error {
	_, err := f.Host.Folders.Upsert(toFake(space, folderSpec), nil)
	return err
}

func (f *Folders) List(space string) (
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
	folderSpec spec.Spec,
) domainfolder.Spec {
	return domainfolder.Spec{
		SpaceID: space,
		Key:     folderSpec.Key,
		Parent:  folderSpec.Parent,
		Path:    folderSpec.Path,
		Style: domainfolder.Style{
			Icon:      folderSpec.Style.Icon,
			Font:      string(folderSpec.Style.Font),
			Label:     folderSpec.Style.Label,
			Subtext:   folderSpec.Style.Subtext,
			TitleFrom: string(folderSpec.Style.TitleFrom),
			View:      folderSpec.Style.View,
		},
		State:     domainfolder.State{Phase: string(folderSpec.State.Phase), Detail: folderSpec.State.Detail},
		ForThread: folderSpec.ForThread,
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
