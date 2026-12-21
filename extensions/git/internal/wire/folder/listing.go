package folder

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	folderstore "github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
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

func storedOf(listed spec.Folder) folderstore.Entry {
	return folderstore.Entry{
		ID:       listed.ID,
		Rev:      listed.Rev,
		Detached: listed.Detached,
		Spec:     specOf(listed.Spec),
	}
}

func specOf(folderSpec spec.Spec) record.Spec {
	return record.Spec{
		Key:    folderSpec.Key,
		Parent: folderSpec.Parent,
		Path:   folderSpec.Path,
		Style: record.Style{
			Icon:      folderSpec.Style.Icon,
			Font:      record.Font(folderSpec.Style.Font),
			Label:     folderSpec.Style.Label,
			Subtext:   folderSpec.Style.Subtext,
			TitleFrom: record.TitleFrom(folderSpec.Style.TitleFrom),
			View:      folderSpec.Style.View,
		},
		State:     record.State{Phase: record.Phase(folderSpec.State.Phase), Detail: folderSpec.State.Detail},
		ForThread: folderSpec.ForThread,
	}
}
