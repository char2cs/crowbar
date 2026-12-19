package provision

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/provision"
)

type listing struct {
	listing folder.Listing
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

func specOf(specValue folder.Spec) provision.Spec {
	return provision.Spec{
		Key:    specValue.Key,
		Parent: specValue.Parent,
		Path:   specValue.Path,
		Style: provision.Style{
			Icon:      specValue.Style.Icon,
			Font:      provision.Font(specValue.Style.Font),
			Label:     specValue.Style.Label,
			Subtext:   specValue.Style.Subtext,
			TitleFrom: provision.TitleFrom(specValue.Style.TitleFrom),
			View:      specValue.Style.View,
		},
		State:     provision.State{Phase: provision.Phase(specValue.State.Phase), Detail: specValue.State.Detail},
		ForThread: specValue.ForThread,
	}
}
