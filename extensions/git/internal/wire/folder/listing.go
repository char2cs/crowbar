package folder

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	folderstore "github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	domainfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/folder/internal/store"
)

type Listing struct {
	index store.Index
}

func NewListing(index store.Index) Listing {
	return Listing{index: index}
}

func (l Listing) List(space string) (
	stored []folderstore.Entry,
	err error,
) {
	listed, err := l.index.List(space)
	if err != nil {
		return nil, err
	}
	stored = make([]folderstore.Entry, 0, len(listed))
	for _, entry := range listed {
		stored = append(stored, storedOf(entry))
	}
	return stored, nil
}

func storedOf(listed domainfolder.Folder) folderstore.Entry {
	return folderstore.Entry{
		ID:       listed.ID,
		Rev:      listed.Rev,
		Detached: listed.Detached,
		Spec:     specOf(listed.Spec),
	}
}

func specOf(spec domainfolder.Spec) record.Spec {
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
