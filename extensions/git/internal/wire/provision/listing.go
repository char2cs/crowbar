package provision

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/provision"
)

type listing struct {
	listing store.Listing
}

func (l listing) List(space string) (
	specs []provision.Spec,
	err error,
) {
	stored, err := l.listing.List(space)
	if err != nil {
		return nil, err
	}
	specs = make([]provision.Spec, 0, len(stored))
	for _, entry := range stored {
		specs = append(specs, specOf(entry.Spec))
	}
	return specs, nil
}

func specOf(spec record.Spec) provision.Spec {
	return provision.Spec{
		Key:    spec.Key,
		Parent: spec.Parent,
		Path:   spec.Path,
		Style: provision.Style{
			Icon:      spec.Style.Icon,
			Font:      provision.Font(spec.Style.Font),
			Label:     spec.Style.Label,
			Subtext:   spec.Style.Subtext,
			TitleFrom: provision.TitleFrom(spec.Style.TitleFrom),
			View:      spec.Style.View,
		},
		State:     provision.State{Phase: provision.Phase(spec.State.Phase), Detail: spec.State.Detail},
		ForThread: spec.ForThread,
	}
}
