package provision

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/style"
)

type listing struct {
	listing folder.Listing
}

func (l listing) List(space string) (
	specs []spec.Spec,
	err error,
) {
	stored, err := l.listing.List(space)
	if err != nil {
		return nil, err
	}
	specs = make([]spec.Spec, 0, len(stored))
	for _, entry := range stored {
		specs = append(specs, specOf(entry.Spec))
	}
	return specs, nil
}

func specOf(specValue folder.Spec) spec.Spec {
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
