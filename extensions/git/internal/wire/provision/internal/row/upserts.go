package row

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	domainspec "github.com/char2cs/crowbar/extensions/git/internal/provision/spec"
)

type Upserts struct {
	Listing store.Listing
	Upserts store.Upserts
}

func (u Upserts) Upsert(
	space string,
	spec domainspec.Spec,
) error {
	rev, err := u.revisionOf(space, spec.Key)
	if err != nil {
		return err
	}
	_, err = u.Upserts.Upsert(space, folderSpecOf(spec), rev)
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

func folderSpecOf(spec domainspec.Spec) record.Spec {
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
