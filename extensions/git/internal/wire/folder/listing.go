package folder

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/folder/internal/store"
)

type Listing struct {
	index store.Index
}

func NewListing(index store.Index) Listing {
	return Listing{index: index}
}

func (l Listing) List(space string) (
	stored []folder.Stored,
	err error,
) {
	listed, err := l.index.List(space)
	if err != nil {
		return nil, err
	}
	stored = make([]folder.Stored, 0, len(listed))
	for _, entry := range listed {
		stored = append(stored, storedOf(entry))
	}
	return stored, nil
}

func storedOf(listed hostfolder.Folder) folder.Stored {
	return folder.Stored{
		ID:       listed.ID,
		Rev:      listed.Rev,
		Detached: listed.Detached,
		Spec:     specOf(listed.Spec),
	}
}

func specOf(spec hostfolder.Spec) folder.Spec {
	return folder.Spec{
		Key:    spec.Key,
		Parent: spec.Parent,
		Path:   spec.Path,
		Style: folder.Style{
			Icon:      spec.Style.Icon,
			Font:      folder.Font(spec.Style.Font),
			Label:     spec.Style.Label,
			Subtext:   spec.Style.Subtext,
			TitleFrom: folder.TitleFrom(spec.Style.TitleFrom),
			View:      spec.Style.View,
		},
		State:     folder.State{Phase: folder.Phase(spec.State.Phase), Detail: spec.State.Detail},
		ForThread: spec.ForThread,
	}
}
