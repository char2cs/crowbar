package provision

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/provision"
)

type upserts struct {
	listing folder.Listing
	upserts folder.Upserts
}

func (u upserts) Upsert(
	space string,
	value provision.Spec,
) error {
	rev, err := u.revisionOf(space, value.Key)
	if err != nil {
		return err
	}
	_, err = u.upserts.Upsert(space, folderSpecOf(value), rev)
	return err
}

func (u upserts) revisionOf(
	space string,
	key string,
) (
	rev uint64,
	err error,
) {
	stored, err := u.listing.List(space)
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

func folderSpecOf(value provision.Spec) folder.Spec {
	return folder.Spec{
		Key:    value.Key,
		Parent: value.Parent,
		Path:   value.Path,
		Style: folder.Style{
			Icon:      value.Style.Icon,
			Font:      folder.Font(value.Style.Font),
			Label:     value.Style.Label,
			Subtext:   value.Style.Subtext,
			TitleFrom: folder.TitleFrom(value.Style.TitleFrom),
			View:      value.Style.View,
		},
		State:     folder.State{Phase: folder.Phase(value.State.Phase), Detail: value.State.Detail},
		ForThread: value.ForThread,
	}
}
