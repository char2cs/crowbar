package row

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	spec "github.com/char2cs/crowbar/extensions/git/internal/provision/spec"
)

type Upserts struct {
	Listing store.Listing
	Upserts store.Upserts
}

func (u Upserts) Upsert(
	space string,
	folderSpec spec.Spec,
) error {
	rev, err := u.revisionOf(space, folderSpec.Key)
	if err != nil {
		return err
	}
	_, err = u.Upserts.Upsert(space, folderSpecOf(folderSpec), rev)
	return err
}

func (u Upserts) revisionOf(
	space string,
	key string,
) (
	rev uint64,
	err error,
) {
	stored, err := u.Listing.List(space)
	if err != nil {
		return 0, err
	}
	for _, entry := range stored {
		if entry.Spec.Key == key {
			return entry.Rev, nil
		}
	}
	return 0, nil
}

func folderSpecOf(folderSpec spec.Spec) record.Spec {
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
