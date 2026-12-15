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
	spec provision.Spec,
) error {
	rev, err := u.revisionOf(space, spec.Key)
	if err != nil {
		return err
	}
	_, err = u.upserts.Upsert(space, folderSpecOf(spec), rev)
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

func folderSpecOf(spec provision.Spec) folder.Spec {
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
